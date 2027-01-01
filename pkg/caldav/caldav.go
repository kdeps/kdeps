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

// Package caldav reads and changes a calendar on a server (CalDAV, RFC 4791),
// such as iCloud, Nextcloud and Fastmail.
package caldav

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"

	"github.com/kdeps/kdeps/v3/pkg/nethosts"
	"github.com/kdeps/kdeps/v3/pkg/version"
)

const (
	methodFind   = "PROPFIND"
	methodReport = "REPORT"

	layoutUTC    = "20060102T150405Z"
	requestTime  = 30 * time.Second
	maxBytes     = 32 << 20
	maxRedirects = 5
	compEvent    = "VEVENT"
)

// plainName is an id that every server takes as the name of a file.
var plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9@._-]{0,99}$`)

// ErrChanged is an event that somebody else changed at the same moment.
var ErrChanged = errors.New("the event changed on the server at the same moment: run it again")

// Account is a sign-in on a calendar server.
type Account struct {
	// URL is the server, or one calendar on it.
	URL      string
	Username string
	Password string
}

// Client talks to the server of an account.
type Client struct {
	base    *url.URL
	account Account
	http    *http.Client
}

// Calendar is one calendar on the server.
type Calendar struct {
	Name string
	URL  *url.URL
}

// Object is the file of one event, with all its changed repeats.
type Object struct {
	URL  *url.URL
	ETag string
	Data []byte
}

// New checks the account. The password goes over an encrypted connection only,
// or to this computer and the local network.
func New(account Account) (*Client, error) {
	raw := strings.TrimSpace(account.URL)
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	base, err := url.Parse(raw)
	if err != nil || base.Host == "" {
		return nil, errors.New("CALDAV_URL is not an address, such as https://caldav.icloud.com")
	}
	base.User = nil
	c := &Client{base: base, account: account}
	c.http = &http.Client{
		Timeout: requestTime,
		// Go would change the method and drop the body.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return c, c.trusts(base)
}

// Host is the server, for a message.
func (c *Client) Host() string { return c.base.Host }

// trusts reports an address that must not get the password.
func (c *Client) trusts(to *url.URL) error {
	switch to.Scheme {
	case "https":
	case "http":
		local, err := nethosts.Parse("", []string{nethosts.Local})
		if err != nil {
			return err
		}
		if !local.Allows(to.Hostname()) {
			return fmt.Errorf("%s has no encryption, so kdeps does not send the password: use https", to.Host)
		}
	default:
		return fmt.Errorf("%s:// is not an address of a calendar server: use https://", to.Scheme)
	}
	// iCloud answers with another host of its own: p01-caldav.icloud.com.
	if site(to.Hostname()) != site(c.base.Hostname()) {
		return fmt.Errorf("the server sends kdeps to another site (%s): set CALDAV_URL to that address "+
			"when it is correct", to.Host)
	}
	return nil
}

func site(host string) string {
	if nethosts.ThisComputer(host) || strings.Trim(host, "0123456789.") == "" {
		return host
	}
	if name, err := publicsuffix.EffectiveTLDPlusOne(strings.ToLower(host)); err == nil {
		return name
	}
	return host
}

type multiStatus struct {
	Responses []response `xml:"DAV: response"`
}

type response struct {
	Href  string     `xml:"DAV: href"`
	Stats []propStat `xml:"DAV: propstat"`
}

type propStat struct {
	Status string `xml:"DAV: status"`
	Prop   props  `xml:"DAV: prop"`
}

type href struct {
	Href string `xml:"DAV: href"`
}

type props struct {
	Name      string    `xml:"DAV: displayname"`
	Principal href      `xml:"DAV: current-user-principal"`
	Type      kinds     `xml:"DAV: resourcetype"`
	ETag      string    `xml:"DAV: getetag"`
	Home      href      `xml:"urn:ietf:params:xml:ns:caldav calendar-home-set"`
	Data      string    `xml:"urn:ietf:params:xml:ns:caldav calendar-data"`
	Parts     partNames `xml:"urn:ietf:params:xml:ns:caldav supported-calendar-component-set"`
}

type kinds struct {
	Calendar *struct{} `xml:"urn:ietf:params:xml:ns:caldav calendar"`
}

type partNames struct {
	Parts []struct {
		Name string `xml:"name,attr"`
	} `xml:"urn:ietf:params:xml:ns:caldav comp"`
}

// found is the part of a response that the server has.
func (r response) found() props {
	for _, s := range r.Stats {
		if s.Status == "" || strings.Contains(s.Status, " 200") {
			return s.Prop
		}
	}
	return props{}
}

func (p props) holdsEvents() bool {
	if p.Type.Calendar == nil {
		return false
	}
	if len(p.Parts.Parts) == 0 {
		return true
	}
	for _, part := range p.Parts.Parts {
		if strings.EqualFold(part.Name, compEvent) {
			return true
		}
	}
	return false
}

const findBody = `<?xml version="1.0" encoding="utf-8"?>
<d:propfind xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav"><d:prop><d:displayname/><d:resourcetype/>` +
	`<d:current-user-principal/><c:calendar-home-set/><c:supported-calendar-component-set/></d:prop></d:propfind>`

// start asks the address of the account, and else the address that the standard
// has for this: the address of a server itself often knows no calendars.
func (c *Client) start(ctx context.Context) (*url.URL, []response, error) {
	at, first, err := c.find(ctx, c.base, "0")
	if err == nil && len(first) > 0 {
		return at, first, nil
	}
	var denied *statusError
	if errors.As(err, &denied) && denied.signIn() {
		return nil, nil, err
	}
	at, first, knownErr := c.find(ctx, c.base.ResolveReference(&url.URL{Path: "/.well-known/caldav"}), "0")
	if knownErr != nil {
		return nil, nil, err // nil when the server answered, with no calendar in it
	}
	return at, first, nil
}

// Calendars gives the calendars of the account that hold events. When the
// address of the account is one calendar, it is the only one.
func (c *Client) Calendars(ctx context.Context) ([]Calendar, error) {
	at, first, err := c.start(ctx)
	if err != nil {
		return nil, err
	}
	if len(first) == 0 {
		return nil, errNoCalendars(c.base.Host)
	}
	own := first[0].found()
	if own.holdsEvents() {
		return []Calendar{{Name: own.Name, URL: at}}, nil
	}
	home := own.Home.Href
	if home == "" && own.Principal.Href != "" {
		principal, urlErr := at.Parse(own.Principal.Href)
		if urlErr != nil {
			return nil, urlErr
		}
		var answer []response
		if at, answer, err = c.find(ctx, principal, "0"); err != nil {
			return nil, err
		}
		if len(answer) > 0 {
			home = answer[0].found().Home.Href
		}
	}
	if home == "" {
		return nil, errNoCalendars(c.base.Host)
	}
	folder, err := at.Parse(home)
	if err != nil {
		return nil, err
	}
	return c.inFolder(ctx, folder)
}

func errNoCalendars(host string) error {
	return fmt.Errorf("%s is not a calendar server, or CALDAV_URL needs a longer address: "+
		"look for CalDAV in the help of the provider", host)
}

func (c *Client) inFolder(ctx context.Context, folder *url.URL) ([]Calendar, error) {
	at, list, err := c.find(ctx, folder, "1")
	if err != nil {
		return nil, err
	}
	var out []Calendar
	for _, r := range list {
		p := r.found()
		if !p.holdsEvents() {
			continue
		}
		to, urlErr := at.Parse(r.Href)
		if urlErr != nil {
			return nil, urlErr
		}
		out = append(out, Calendar{Name: p.Name, URL: to})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the account on %s has no calendar for events: make one first, "+
			"in the calendar program or on the website of the server", c.base.Host)
	}
	slices.SortStableFunc(out, func(a, b Calendar) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// Period gives the events in a period.
func (c *Client) Period(ctx context.Context, calendar Calendar, from, to time.Time) ([]Object, error) {
	return c.query(ctx, calendar, fmt.Sprintf(`<c:time-range start="%s" end="%s"/>`,
		from.UTC().Format(layoutUTC), to.UTC().Format(layoutUTC)))
}

// ByID gives the event with the UID, and false when there is none.
func (c *Client) ByID(ctx context.Context, calendar Calendar, id string) (Object, bool, error) {
	var text bytes.Buffer
	if err := xml.EscapeText(&text, []byte(id)); err != nil {
		return Object{}, false, err
	}
	found, err := c.query(ctx, calendar, `<c:prop-filter name="UID"><c:text-match collation="i;octet">`+
		text.String()+`</c:text-match></c:prop-filter>`)
	if err != nil {
		return Object{}, false, err
	}
	for _, one := range found {
		// text-match also finds an id that has this one in it.
		lines := strings.NewReplacer("\r\n ", "", "\r\n\t", "", "\n ", "", "\n\t", "").Replace(string(one.Data))
		for line := range strings.Lines(lines) {
			if strings.TrimSpace(line) == "UID:"+id {
				return one, true, nil
			}
		}
	}
	return Object{}, false, nil
}

func (c *Client) query(ctx context.Context, calendar Calendar, filter string) ([]Object, error) {
	body := `<?xml version="1.0" encoding="utf-8"?>
<c:calendar-query xmlns:d="DAV:" xmlns:c="urn:ietf:params:xml:ns:caldav"><d:prop><d:getetag/><c:calendar-data/></d:prop>` +
		`<c:filter><c:comp-filter name="VCALENDAR"><c:comp-filter name="VEVENT">` + filter +
		`</c:comp-filter></c:comp-filter></c:filter></c:calendar-query>`
	at, list, err := c.multi(ctx, methodReport, calendar.URL, "1", body)
	if err != nil {
		return nil, err
	}
	var out []Object
	for _, r := range list {
		p := r.found()
		if p.Data == "" {
			continue
		}
		to, urlErr := at.Parse(r.Href)
		if urlErr != nil {
			return nil, urlErr
		}
		out = append(out, Object{URL: to, ETag: p.ETag, Data: []byte(p.Data)})
	}
	return out, nil
}

// Create puts a new event with the UID in the calendar.
func (c *Client) Create(ctx context.Context, calendar Calendar, id string, data []byte) error {
	name := id
	if !plainName.MatchString(name) {
		name = fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
	}
	folder := *calendar.URL
	folder.Path = strings.TrimSuffix(folder.Path, "/") + "/"
	folder.RawPath = ""
	return c.change(ctx, http.MethodPut, folder.JoinPath(name+".ics"),
		http.Header{"If-None-Match": {"*"}}, data)
}

// Update replaces the event, when nobody else changed it.
func (c *Client) Update(ctx context.Context, object Object, data []byte) error {
	return c.change(ctx, http.MethodPut, object.URL, match(object), data)
}

// Delete removes the event, when nobody else changed it.
func (c *Client) Delete(ctx context.Context, object Object) error {
	return c.change(ctx, http.MethodDelete, object.URL, match(object), nil)
}

func match(object Object) http.Header {
	if object.ETag == "" {
		return http.Header{}
	}
	return http.Header{"If-Match": {object.ETag}}
}

func (c *Client) change(ctx context.Context, method string, to *url.URL, head http.Header, data []byte) error {
	if data != nil {
		head.Set("Content-Type", "text/calendar; charset=utf-8")
	}
	_, _, err := c.do(ctx, method, to, head, data)
	var status *statusError
	if errors.As(err, &status) && status.code == http.StatusPreconditionFailed {
		return ErrChanged
	}
	return err
}

func (c *Client) find(ctx context.Context, to *url.URL, depth string) (*url.URL, []response, error) {
	return c.multi(ctx, methodFind, to, depth, findBody)
}

func (c *Client) multi(
	ctx context.Context, method string, to *url.URL, depth, body string,
) (*url.URL, []response, error) {
	at, data, err := c.do(ctx, method, to, http.Header{
		"Depth": {depth}, "Content-Type": {"application/xml; charset=utf-8"},
	}, []byte(body))
	if err != nil {
		return nil, nil, err
	}
	var out multiStatus
	if err = xml.Unmarshal(data, &out); err != nil {
		return nil, nil, errNoCalendars(to.Host)
	}
	return at, out.Responses, nil
}

// do sends a request, follows redirects, and gives the address that answered.
func (c *Client) do(
	ctx context.Context, method string, to *url.URL, head http.Header, body []byte,
) (*url.URL, []byte, error) {
	for range maxRedirects {
		if err := c.trusts(to); err != nil {
			return nil, nil, err
		}
		next, data, err := c.once(ctx, method, to, head, body)
		if err != nil || next == nil {
			return to, data, err
		}
		to = next
	}
	return nil, nil, fmt.Errorf("%s redirects too often", to.Host)
}

// once sends one request. It gives an address when the answer is a redirect.
func (c *Client) once(
	ctx context.Context, method string, to *url.URL, head http.Header, body []byte,
) (*url.URL, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, to.String(), bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.Header = head.Clone()
	req.Header.Set("User-Agent", "kdeps/"+version.Version)
	req.SetBasicAuth(c.account.Username, c.account.Password)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, nil, err
	}
	if len(data) > maxBytes {
		return nil, nil, fmt.Errorf("%s: the answer is too large: use a shorter period", to.Host)
	}
	if location := resp.Header.Get("Location"); location != "" && resp.StatusCode >= http.StatusMultipleChoices &&
		resp.StatusCode < http.StatusBadRequest {
		next, urlErr := to.Parse(location)
		return next, nil, urlErr
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, nil, &statusError{host: to.Host, code: resp.StatusCode, status: resp.Status}
	}
	return nil, data, nil
}

type statusError struct {
	host   string
	status string
	code   int
}

func (e *statusError) signIn() bool { return e.code == http.StatusUnauthorized }

func (e *statusError) Error() string {
	switch {
	case e.signIn() && strings.HasSuffix(e.host, "icloud.com"):
		return "iCloud refused the sign-in: CALDAV_PASSWORD is an app-specific password, from https://account.apple.com"
	case e.signIn():
		return e.host + " refused the sign-in: check CALDAV_USERNAME and CALDAV_PASSWORD. " +
			"Many providers take an app password, not the password of the account"
	case e.code == http.StatusForbidden:
		return e.host + " answered " + e.status + ": the account cannot change this calendar"
	}
	return e.host + " answered " + e.status
}
