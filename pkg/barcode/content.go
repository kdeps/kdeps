// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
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

package barcode

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// The helpers that make the text of a QR code that a phone acts on.
const (
	keyURL     = "url"
	keyWifi    = "wifi"
	keyContact = "contact"
	keyEmail   = "email"
	keyPhone   = "phone"
	keySMS     = "sms"
	keyGeo     = "geo"
)

func contentKeys() []string {
	return []string{keyURL, keyWifi, keyContact, keyEmail, keyPhone, keySMS, keyGeo}
}

// content is the text of the code: text itself, or what one of the helpers
// makes of its fields.
func content(raw map[string]any) (string, error) {
	var given []string
	for _, key := range append([]string{keyText}, contentKeys()...) {
		if _, ok := raw[key]; ok {
			given = append(given, key)
		}
	}
	switch len(given) {
	case 0:
		return "", fmt.Errorf("a code needs its text: give text, or one of %s", strings.Join(contentKeys(), ", "))
	case 1:
	default:
		return "", fmt.Errorf("a code holds one text: give one of %s, not %d of them",
			strings.Join(given, ", "), len(given))
	}
	key, value := given[0], raw[given[0]]
	var out string
	var err error
	switch key {
	case keyText:
		out = plain(value)
	case keyURL:
		out = strings.TrimSpace(plain(value))
		if u, pErr := url.Parse(out); pErr != nil || u.Scheme == "" || u.Host == "" {
			err = fmt.Errorf("url %q is not a web address: it starts with https://", out)
		}
	case keyWifi:
		out, err = wifiText(value)
	case keyContact:
		out, err = contactText(value)
	case keyEmail:
		out, err = emailText(value)
	case keyPhone:
		out = "tel:" + strings.ReplaceAll(strings.TrimSpace(plain(value)), " ", "")
	case keySMS:
		out, err = smsText(value)
	case keyGeo:
		out, err = geoText(value)
	}
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "", errors.New("the text of the code is empty")
	}
	return out, nil
}

// plain is a value as text: a whole number has no ".0" and no exponent.
func plain(value any) string {
	if f, ok := value.(float64); ok && f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10)
	}
	return fmt.Sprint(value)
}

// fields reads the settings of a helper, and refuses a name it does not know.
func fields(helper string, value any, names ...string) (map[string]string, error) {
	in, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s needs its fields: %s: {%s: ...}", helper, helper, strings.Join(names, ", "))
	}
	out := map[string]string{}
	for key, v := range in {
		name := snake(key)
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("%q is not a field of %s: the fields are %s", key, helper, strings.Join(names, ", "))
		}
		if v != nil {
			out[name] = strings.TrimSpace(plain(v))
		}
	}
	return out, nil
}

// escape puts a backslash before the characters that end a field.
func escape(s, special string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(special, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// wifiText is the text that lets a phone join a Wi-Fi network.
func wifiText(value any) (string, error) {
	f, err := fields(keyWifi, value, "ssid", "name", "password", "security", "hidden")
	if err != nil {
		return "", err
	}
	ssid := f["ssid"]
	if ssid == "" {
		ssid = f["name"]
	}
	if ssid == "" {
		return "", errors.New("wifi needs ssid, the name of the network")
	}
	security := strings.ToUpper(f["security"])
	switch security {
	case "":
		security = "WPA"
		if f["password"] == "" {
			security = "nopass"
		}
	case "WPA", "WEP":
	case "WPA2", "WPA3", "WPA/WPA2", "WPA2/WPA3":
		security = "WPA"
	case "NONE", "NOPASS", "OPEN":
		security = "nopass"
	default:
		return "", fmt.Errorf("wifi security %q is not known: write WPA, WEP or none", f["security"])
	}
	if security != "nopass" && f["password"] == "" {
		return "", errors.New("wifi needs password, or security: none for an open network")
	}
	const special = `\;,":`
	out := "WIFI:T:" + security + ";S:" + escape(ssid, special) + ";"
	if security != "nopass" {
		out += "P:" + escape(f["password"], special) + ";"
	}
	if h := strings.ToLower(f["hidden"]); h == "true" || h == "yes" {
		out += "H:true;"
	}
	return out + ";", nil
}

// contactText is a vCard, which a phone adds to its contacts.
func contactText(value any) (string, error) {
	names := []string{"name", "first_name", "last_name", "phone", "email", "org", "title", "url", "address", "note"}
	f, err := fields(keyContact, value, names...)
	if err != nil {
		return "", err
	}
	full := f["name"]
	if full == "" {
		full = strings.TrimSpace(f["first_name"] + " " + f["last_name"])
	}
	if full == "" {
		return "", errors.New("contact needs name")
	}
	first, last := f["first_name"], f["last_name"]
	if first == "" && last == "" {
		if i := strings.LastIndex(full, " "); i > 0 {
			first, last = full[:i], full[i+1:]
		} else {
			first = full
		}
	}
	const special = `\;,`
	esc := func(s string) string { return strings.ReplaceAll(escape(s, special), "\n", `\n`) }
	lines := []string{"BEGIN:VCARD", "VERSION:3.0", "N:" + esc(last) + ";" + esc(first), "FN:" + esc(full)}
	for _, line := range []struct{ name, prefix string }{
		{"org", "ORG:"}, {"title", "TITLE:"}, {"phone", "TEL:"}, {"email", "EMAIL:"},
		{"url", "URL:"}, {"address", "ADR:;;"}, {"note", "NOTE:"},
	} {
		if v := f[line.name]; v != "" {
			lines = append(lines, line.prefix+esc(v))
		}
	}
	return strings.Join(append(lines, "END:VCARD"), "\n"), nil
}

// emailText is a mailto: address, with a subject and a text when given.
func emailText(value any) (string, error) {
	f := map[string]string{}
	if _, isMap := value.(map[string]any); isMap {
		var err error
		if f, err = fields(keyEmail, value, "to", "subject", "body"); err != nil {
			return "", err
		}
	} else {
		f["to"] = strings.TrimSpace(plain(value))
	}
	if !strings.Contains(f["to"], "@") {
		return "", fmt.Errorf("email needs the address to write to, not %q", f["to"])
	}
	q := url.Values{}
	for _, name := range []string{"subject", "body"} {
		if f[name] != "" {
			q.Set(name, f[name])
		}
	}
	out := "mailto:" + f["to"]
	if len(q) > 0 {
		out += "?" + strings.ReplaceAll(q.Encode(), "+", "%20")
	}
	return out, nil
}

// smsText opens a new message to a number, with a text when given.
func smsText(value any) (string, error) {
	f := map[string]string{}
	if _, isMap := value.(map[string]any); isMap {
		var err error
		if f, err = fields(keySMS, value, "to", "text"); err != nil {
			return "", err
		}
	} else {
		f["to"] = plain(value)
	}
	to := strings.ReplaceAll(strings.TrimSpace(f["to"]), " ", "")
	if to == "" {
		return "", errors.New("sms needs to, the phone number")
	}
	if f["text"] == "" {
		return "sms:" + to, nil
	}
	return "SMSTO:" + to + ":" + f["text"], nil
}

// geoText is a place on the map.
func geoText(value any) (string, error) {
	f, err := fields(keyGeo, value, "latitude", "longitude", "lat", "lon", "lng")
	if err != nil {
		return "", err
	}
	lat, lon := f["latitude"], f["longitude"]
	if lat == "" {
		lat = f["lat"]
	}
	for _, short := range []string{"lon", "lng"} {
		if lon == "" {
			lon = f[short]
		}
	}
	if lat == "" || lon == "" {
		return "", errors.New("geo needs latitude and longitude")
	}
	return "geo:" + lat + "," + lon, nil
}
