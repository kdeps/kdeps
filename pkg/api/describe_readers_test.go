package api_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
)

// kdeps run --background, kdeps running and kdeps stop read the file of a run
// while the run writes it. Windows does not let a file be replaced that another
// process reads: a change that is lost there leaves kdeps restart waiting.
func TestDescribe_WhileOthersRead(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	srv := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }),
	)
	defer srv.Close()
	file := fmt.Sprintf("%s/api-%d.json", api.AdvertiseDir(), os.Getpid())
	require.NoError(t, os.MkdirAll(api.AdvertiseDir(), 0o700))
	require.NoError(
		t,
		os.WriteFile(
			file,
			[]byte(fmt.Sprintf(`{"pid":%d,"addr":%q}`, os.Getpid(), strings.TrimPrefix(srv.URL, "http://"))),
			0o600,
		),
	)

	done := make(chan struct{})
	var readers, writers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					_, _ = os.ReadFile(file)
					time.Sleep(time.Millisecond)
				}
			}
		})
	}
	// Two parts of one run describe it at the same time: neither change is lost.
	const changes = 50
	errs := make(chan error, 2*changes)
	for _, field := range []func(ep *api.Endpoint){
		func(ep *api.Endpoint) { ep.Name += "n" },
		func(ep *api.Endpoint) { ep.URL += "u" },
	} {
		writers.Go(func() {
			for range changes {
				errs <- api.Describe(field)
			}
		})
	}
	writers.Wait()
	close(done)
	readers.Wait()
	close(errs)
	for err := range errs {
		assert.NoError(t, err)
	}
	got := api.Endpoints(t.Context())
	require.Len(t, got, 1)
	assert.Len(t, got[0].Name, changes)
	assert.Len(t, got[0].URL, changes)
}

// A run that ends while a part of it still says something: its file stays away.
func TestDescribe_WhileTheRunEnds(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	srv, err := api.Start(t.Context(), "", "")
	require.NoError(t, err)
	for range 50 {
		withdraw, adErr := api.Advertise(t.Context(), srv, home)
		require.NoError(t, adErr)
		var late sync.WaitGroup
		started := make(chan struct{})
		late.Go(func() {
			for i := range 20 {
				assert.NoError(t, api.Describe(func(ep *api.Endpoint) { ep.Ready = true }))
				if i == 0 {
					close(started)
				}
			}
		})
		<-started
		withdraw()
		late.Wait()
		left, readErr := os.ReadDir(api.AdvertiseDir())
		require.NoError(t, readErr)
		require.Empty(t, left)
	}
}
