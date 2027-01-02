// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

package license

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const goodSeller = "kdeps_seller_good"

// sellerMarket is a marketplace with one seller. polls counts the sign-in
// polls: the third one signs the seller in.
func sellerMarket(t *testing.T) (*httptest.Server, *int) {
	t.Helper()
	polls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := r.Method + " " + r.URL.Path
		switch route {
		case "POST /api/v1/seller/device":
			_, _ = w.Write([]byte(`{"handle":"h1","user_code":"ABCD-1234",` +
				`"verification_uri":"https://github.com/login/device","expires_in":900,"interval":0}`))
			return
		case "POST /api/v1/seller/device/token":
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"handle":"h1"}` {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"This sign-in is over. Start it again."}`))
				return
			}
			polls++
			if polls < 3 {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"pending":true,"slow_down":false}`))
				return
			}
			_, _ = w.Write([]byte(`{"token":"` + goodSeller + `","login":"acme"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+goodSeller {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch route {
		case "GET /api/v1/seller":
			_, _ = w.Write([]byte(`{"login":"acme","commission_percent":15,` +
				`"payouts_set_up":true,"min_payout_cents":5000,` +
				`"balance":{"currency":"USD","held_cents":850,"available_cents":8500,"paid_cents":100},` +
				`"listings":["pack"],"sales":[{"listing":"pack","sales":2,"seller_cents":9350}],` +
				`"payouts":[{"amount_cents":100,"sent":true,"created_at":1900000000}]}`))
		case "DELETE /api/v1/seller":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "POST /api/v1/seller/payouts":
			_, _ = w.Write([]byte(`{"ready":false,"url":"https://connect.stripe.com/setup/x"}`))
		case "PUT /api/v1/seller/archive/pack/1.0.0":
			body, _ := io.ReadAll(r.Body)
			if string(body) == "bad" {
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = w.Write([]byte(`{"error":"kdeps.io did not accept the archive: ` +
					`the archive is not a .tar.gz file"}`))
				return
			}
			if string(body) == "odd" {
				_, _ = w.Write([]byte(`{}`))
				return
			}
			_, _ = w.Write([]byte(`{"name":"pack","version":"1.0.0","group":"` + r.URL.Query().Get("group") +
				`","sha256":"abc","size":7,"files":1,"items":["tools/a"],` +
				`"tarball":"https://kdeps.io/api/v1/download/pack/1.0.0"}`))
		case "PUT /api/v1/seller/archive/down/1.0.0":
			w.WriteHeader(http.StatusBadGateway)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`not json`))
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv(URLEnv, srv.URL)
	return srv, &polls
}

func TestSellerTokenFile(t *testing.T) {
	dir := home(t)
	t.Setenv(SellerTokenEnv, "")
	assert.Empty(t, SellerToken())
	removed, err := RemoveSellerToken()
	require.NoError(t, err)
	assert.False(t, removed)

	require.NoError(t, SaveSellerToken(" "+goodSeller+"\n"))
	data, err := os.ReadFile(filepath.Join(dir, ".kdeps", "seller.token"))
	require.NoError(t, err)
	assert.Equal(t, goodSeller+"\n", string(data))
	assert.Equal(t, goodSeller, SellerToken())

	t.Setenv(SellerTokenEnv, "kdeps_seller_env")
	assert.Equal(t, "kdeps_seller_env", SellerToken())
	t.Setenv(SellerTokenEnv, "")

	removed, err = RemoveSellerToken()
	require.NoError(t, err)
	assert.True(t, removed)

	// With no home folder there is no token file.
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("home", "")
	assert.Empty(t, SellerToken())
	require.Error(t, SaveSellerToken("t"))
	_, err = RemoveSellerToken()
	require.Error(t, err)
}

func TestSaveSellerToken_NeedsADirectory(t *testing.T) {
	dir := home(t)
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".kdeps"), []byte("file"), 0o600))
	require.Error(t, SaveSellerToken("t"))
}

func TestSellerLogin(t *testing.T) {
	_, polls := sellerMarket(t)
	ctx := context.Background()
	d, err := StartSellerLogin(ctx)
	require.NoError(t, err)
	assert.Equal(t, "ABCD-1234", d.UserCode)
	assert.Equal(t, "https://github.com/login/device", d.VerificationURI)

	token, login, err := FinishSellerLogin(ctx, d)
	require.NoError(t, err)
	assert.Equal(t, goodSeller, token)
	assert.Equal(t, "acme", login)
	assert.Equal(t, 3, *polls)

	// A sign-in that the marketplace ended.
	_, _, err = FinishSellerLogin(ctx, DeviceLogin{Handle: "old", ExpiresIn: 900})
	require.ErrorContains(t, err, "This sign-in is over")
}

func TestFinishSellerLogin_StopsWhenTheCodeIsOldOrTheContextEnds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"pending":true,"slow_down":true}`))
	}))
	defer srv.Close()
	t.Setenv(URLEnv, srv.URL)

	_, _, err := FinishSellerLogin(context.Background(), DeviceLogin{Handle: "h", ExpiresIn: 0})
	require.ErrorContains(t, err, "too old")

	// slow_down makes the next wait 5 seconds: the context ends first.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, _, err = FinishSellerLogin(ctx, DeviceLogin{Handle: "h", ExpiresIn: 900})
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

func TestStartSellerLogin_Errors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Setenv(URLEnv, srv.URL)
	_, err := StartSellerLogin(context.Background())
	require.ErrorContains(t, err, "no sign-in code")
	srv.Close()
	_, err = StartSellerLogin(context.Background())
	require.ErrorContains(t, err, "reach the marketplace")
}

func TestLookupSeller(t *testing.T) {
	sellerMarket(t)
	ctx := context.Background()
	a, err := LookupSeller(ctx, goodSeller)
	require.NoError(t, err)
	assert.Equal(t, "acme", a.Login)
	assert.Equal(t, 15, a.CommissionPercent)
	assert.True(t, a.PayoutsSetUp)
	assert.Equal(t, SellerBalance{Currency: "USD", Held: 850, Available: 8500, Paid: 100}, a.Balance)
	assert.Equal(t, []string{"pack"}, a.Listings)
	assert.Equal(t, []SellerSale{{Listing: "pack", Sales: 2, SellerCents: 9350}}, a.Sales)
	assert.Equal(t, []SellerPayout{{AmountCents: 100, Sent: true, CreatedAt: 1900000000}}, a.Payouts)

	_, err = LookupSeller(ctx, "")
	require.ErrorIs(t, err, ErrNotSeller)
	_, err = LookupSeller(ctx, "kdeps_seller_wrong")
	require.ErrorIs(t, err, ErrNotSeller)
}

func TestSellerSignOutAndPayouts(t *testing.T) {
	sellerMarket(t)
	ctx := context.Background()
	require.NoError(t, SellerSignOut(ctx, goodSeller))
	require.ErrorIs(t, SellerSignOut(ctx, ""), ErrNotSeller)

	p, err := SetUpPayouts(ctx, goodSeller)
	require.NoError(t, err)
	assert.Equal(t, PayoutSetup{URL: "https://connect.stripe.com/setup/x"}, p)
}

// quickUploadRetry takes the pause out of a second try of an upload.
func quickUploadRetry(t *testing.T) {
	t.Helper()
	old := uploadRetryWait
	uploadRetryWait = time.Millisecond
	t.Cleanup(func() { uploadRetryWait = old })
}

func TestUpload_SendsAgainWhenTheMarketplaceRestarts(t *testing.T) {
	quickUploadRetry(t)
	var calls int
	var answers []int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, "archive", string(body), "each try sends the whole archive")
		if calls <= len(answers) {
			http.Error(w, "Bad Gateway", answers[calls-1])
			return
		}
		_, _ = w.Write([]byte(`{"sha256":"abc"}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(URLEnv, srv.URL)
	ctx := context.Background()

	// A deploy restarts the site under the upload: the second try arrives.
	answers = []int{http.StatusBadGateway, http.StatusServiceUnavailable}
	u, err := Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("archive"))
	require.NoError(t, err)
	assert.Equal(t, "abc", u.SHA256)
	assert.Equal(t, 3, calls)

	// A site that stays away: three tries, then a sentence that says so.
	calls, answers = 0, []int{502, 502, 502, 502}
	_, err = Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("archive"))
	require.ErrorContains(t, err, "restarting or busy (status 502)")
	assert.Equal(t, uploadTries, calls)

	// An upload that was too slow is not sent again: it would be as slow.
	calls, answers = 0, []int{http.StatusRequestTimeout, http.StatusRequestTimeout}
	_, err = Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("archive"))
	require.ErrorContains(t, err, "took longer than the marketplace allows")
	assert.Equal(t, 1, calls)

	// A refused archive is an answer, not a fault: one try.
	calls, answers = 0, []int{http.StatusUnprocessableEntity, http.StatusUnprocessableEntity}
	_, err = Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("archive"))
	require.ErrorContains(t, err, "status 422")
	assert.Equal(t, 1, calls)
}

func TestUpload_SendsAgainWhenTheConnectionBreaks(t *testing.T) {
	quickUploadRetry(t)
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls == 1 {
			conn, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		}
		_, _ = w.Write([]byte(`{"sha256":"abc"}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv(URLEnv, srv.URL)
	u, err := Upload(context.Background(), goodSeller, "pack", "1.0.0", "", []byte("archive"))
	require.NoError(t, err)
	assert.Equal(t, "abc", u.SHA256)
	assert.Equal(t, 2, calls)

	// A stopped command does not wait for another try.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("archive"))
	require.Error(t, err)
	assert.Equal(t, 2, calls)
}

func TestUpload(t *testing.T) {
	quickUploadRetry(t)
	sellerMarket(t)
	ctx := context.Background()
	u, err := Upload(ctx, goodSeller, "pack", "1.0.0", "ledger", []byte("archive"))
	require.NoError(t, err)
	assert.Equal(t, "ledger", u.Group)
	assert.Equal(t, "abc", u.SHA256)
	assert.Equal(t, []string{"tools/a"}, u.Items)
	assert.Equal(t, "https://kdeps.io/api/v1/download/pack/1.0.0", u.Tarball)

	_, err = Upload(ctx, "", "pack", "1.0.0", "", []byte("archive"))
	require.ErrorIs(t, err, ErrNotSeller)
	_, err = Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("bad"))
	require.ErrorContains(t, err, "the archive is not a .tar.gz file")
	_, err = Upload(ctx, goodSeller, "pack", "1.0.0", "", []byte("odd"))
	require.ErrorContains(t, err, "no checksum")
	_, err = Upload(ctx, goodSeller, "down", "1.0.0", "", []byte("archive"))
	require.ErrorContains(t, err, "status 502")
}

func TestList(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = r.Method + " " + r.URL.Path + " " + string(body)
		switch r.URL.Path {
		case "/api/v1/seller/listing/pack":
			_, _ = w.Write([]byte(`{"listed":true,"url":"https://kdeps.io/packages/pack"}`))
		case "/api/v1/seller/listing/odd":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1/seller/listing/held":
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"an archive is held"}`))
		case "/api/v1/seller/listing/signed-out":
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	t.Setenv(URLEnv, srv.URL)
	ctx := context.Background()
	l := Listing{Version: "1.0.0", Type: "workflow", Tags: []string{"crm"}, Pricing: &ListingPrice{OneTime: 49}}

	listed, err := List(ctx, goodSeller, "pack", l)
	require.NoError(t, err)
	assert.Equal(t, "https://kdeps.io/packages/pack", listed.URL)
	assert.Equal(t, "PUT /api/v1/seller/listing/pack "+
		`{"version":"1.0.0","type":"workflow","tags":["crm"],"pricing":{"one-time":49}}`, got)

	_, err = List(ctx, "", "pack", l)
	require.ErrorIs(t, err, ErrNotSeller)
	_, err = List(ctx, goodSeller, "signed-out", l)
	require.ErrorIs(t, err, ErrNotSeller)
	// An older marketplace has no such route.
	_, err = List(ctx, goodSeller, "old", l)
	require.ErrorIs(t, err, ErrNoListingRoute)
	_, err = List(ctx, goodSeller, "held", l)
	require.ErrorContains(t, err, "an archive is held")
	_, err = List(ctx, goodSeller, "odd", l)
	require.ErrorContains(t, err, "no page of the package")
}

func TestSellerJSON_Errors(t *testing.T) {
	srv, _ := sellerMarket(t)
	var out struct{}
	err := sellerJSON(context.Background(), http.MethodGet, "/api/v1/other", goodSeller, &out)
	require.ErrorContains(t, err, "status 404")

	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cut" {
			w.Header().Set("Content-Length", "100")
		}
		_, _ = w.Write([]byte("{"))
	}))
	defer ok.Close()
	t.Setenv(URLEnv, ok.URL)
	err = sellerJSON(context.Background(), http.MethodGet, "/x", goodSeller, &out)
	require.ErrorContains(t, err, "read the marketplace answer")
	err = sellerJSON(context.Background(), http.MethodGet, "/cut", goodSeller, &out)
	require.ErrorContains(t, err, "read the marketplace answer")
	err = sellerJSON(context.Background(), "bad method", "/x", goodSeller, &out)
	require.Error(t, err)

	srv.Close()
}
