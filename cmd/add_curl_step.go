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

package cmd

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"

	"golang.org/x/net/publicsuffix"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/curlcmd"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/yamlnode"
)

// curlKey is one key of a curl command: the variable that holds it, and its
// value, "" when the command has only a placeholder such as YOUR_API_KEY.
type curlKey struct {
	name, value string
}

// curlStep is the http_request step of a curl command.
type curlStep struct {
	req  *curlcmd.Request
	env  map[string]string // the variables of .env
	base string            // the word of the service, for the names of variables
	keys []curlKey
	// fields are the fields of the request that the step reads: {id} of the address.
	fields []string
	// example shows how to send a field of the request in place of a fixed value.
	example string
	saved   bool
	// real writes the values of the keys, to send the request (--try), and
	// not the expressions that read them.
	real bool
}

func newCurlStep(req *curlcmd.Request, env map[string]string) *curlStep {
	// curl sends the text of -d as a form when no header says what it is. The
	// commands in the documentation of APIs mean JSON when the text is JSON.
	if req.Header("Content-Type") == "" && req.BodyFields() != nil {
		req.Headers = append(req.Headers,
			curlcmd.Field{Name: "Content-Type", Value: "application/x-www-form-urlencoded"})
	}
	return &curlStep{req: req, env: env, base: serviceWord(req.URL)}
}

var (
	reNotWord  = regexp.MustCompile(`[^A-Za-z0-9]+`)
	reIDPart   = regexp.MustCompile(`^(v?[0-9.]+|[0-9a-fA-F-]{16,}|api|rest|.*[{}:\x01].*)$`)
	reNumber   = regexp.MustCompile(`^(0|-?[1-9][0-9]{0,14})$`)
	rePathHole = regexp.MustCompile(`/(?:\{([A-Za-z_][A-Za-z0-9_-]*)\}|:([A-Za-z_][A-Za-z0-9_]*))`)
	reKeyName  = regexp.MustCompile(
		`(?i)(api[-_]?key|token|secret|passw|credential|subscription-key|^key$|^auth$|^app_?id$)`)
	reScheme      = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*)\s+(\S.*)$`)
	reDollarName  = regexp.MustCompile(`^\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?$`)
	rePlaceholder = regexp.MustCompile(
		`(?i)^$|your|[<>{}\[\]]|x{4,}|\.\.\.|…|\*{3,}|` +
			`^((api|access|secret|auth)[-_ ]?)*(key|token|secret|password)$`)
)

// serviceWord is the name of a service by its address: GITHUB for
// https://api.github.com/repos. It is API for an address with no name.
func serviceWord(address string) string {
	u, err := url.Parse(strings.NewReplacer("{", "", "}", "", "\x01", "", "\x02", "").Replace(address))
	if err != nil {
		return "API"
	}
	host := u.Hostname()
	if site, siteErr := publicsuffix.EffectiveTLDPlusOne(host); siteErr == nil {
		host = site
	}
	word, rest, _ := strings.Cut(host, ".")
	word = strings.ToUpper(strings.Trim(reNotWord.ReplaceAllString(word, "_"), "_"))
	if word == "" || word == "LOCALHOST" || (word[0] >= '0' && word[0] <= '9') || (rest == "" && u.Host == "") {
		return "API"
	}
	return word
}

// idWord is the name for the step: the last word of the address that is no
// number and no placeholder.
func (s *curlStep) idWord() string {
	_, path, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(s.req.URL, "https://"), "http://"), "/")
	parts := strings.Split(path, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if reIDPart.MatchString(parts[i]) {
			continue
		}
		part, _, _ := strings.Cut(parts[i], ".") // search.json
		if id := strings.Trim(reNotWord.ReplaceAllString(part, "_"), "_"); actionIDPattern.MatchString(id) {
			return id
		}
	}
	return strings.ToLower(s.base)
}

// title says what the step sends, for a person.
func (s *curlStep) title() string {
	return s.req.Method + " " + curlcmd.ShowVars(s.req.URL)
}

// read is an expression in a text, or value when the request goes out now.
func (s *curlStep) read(expr, value string) string {
	if s.real {
		return value
	}
	return "{{ " + expr + " }}"
}

// text is a text of the command with its shell variables as env('NAME').
func (s *curlStep) text(text string) string {
	return curlcmd.ReplaceVars(text, func(name string) string { return s.envRead(name, "") })
}

// envRead reads the variable name, and remembers it with the value that the
// command has for it.
func (s *curlStep) envRead(name, value string) string {
	known := false
	for _, k := range s.keys {
		known = known || k.name == name
	}
	if !known {
		if value == "" {
			value = s.env[name]
		}
		s.keys = append(s.keys, curlKey{name, value})
	}
	for _, k := range s.keys {
		if k.name == name && k.value != "" {
			value = k.value
		}
	}
	if value == "" {
		value = os.Getenv(name)
	}
	return s.read("env('"+name+"')", value)
}

// key is a key in the command, read from the variable SERVICE_KIND.
func (s *curlStep) key(kind, value string) string {
	if strings.Contains(value, "\x01") {
		return s.text(value)
	}
	if m := reDollarName.FindStringSubmatch(value); m != nil {
		return s.envRead(m[1], "")
	}
	if strings.Contains(value, "{{") {
		return value // an expression of kdeps
	}
	if rePlaceholder.MatchString(value) {
		value = ""
	}
	return s.envRead(s.keyName(s.base+"_"+kind, value), value)
}

// keyName is the variable for a key: name, or name_2 and so on when that
// variable has another value.
func (s *curlStep) keyName(name, value string) string {
	used := func(n string) bool {
		for _, k := range s.keys {
			if k.name == n {
				// A placeholder has no value of its own: it means the key that is there.
				return value != "" && k.value != value
			}
		}
		for _, have := range []string{s.env[n], os.Getenv(n)} {
			if have != "" && value != "" && have != value {
				return true
			}
		}
		return false
	}
	free := name
	for n := 2; used(free); n++ {
		free = fmt.Sprintf("%s_%d", name, n)
	}
	return free
}

// keyKind is the end of the variable name for a key that is called name, ""
// when that name is not one of a key.
func keyKind(name string) string {
	lower := strings.ToLower(name)
	switch {
	case lower == "cookie":
		return "COOKIE"
	case !reKeyName.MatchString(name) || strings.HasSuffix(lower, "tokens"):
		return ""
	case strings.Contains(lower, "passw"):
		return "PASSWORD"
	case strings.Contains(lower, "secret"):
		return "SECRET"
	case strings.Contains(lower, "token"):
		return "TOKEN"
	case strings.Contains(lower, "id"):
		return "APP_ID"
	}
	return "API_KEY"
}

// named is the value of the header, parameter or field name.
func (s *curlStep) named(name, value string) string {
	if kind := keyKind(name); kind != "" && (value != "" || strings.EqualFold(name, "authorization")) {
		return s.key(kind, value)
	}
	return s.text(value)
}

// authorization is the value of the header Authorization: the word of the
// scheme, and the key.
func (s *curlStep) authorization(value string) string {
	if strings.Contains(value, "{{") {
		return value
	}
	if m := reScheme.FindStringSubmatch(value); m != nil {
		return m[1] + " " + s.key("TOKEN", m[2])
	}
	switch strings.ToLower(value) {
	case "bearer", "token", "basic": // the shell had no value for $TOKEN
		return value + " " + s.key("TOKEN", "")
	}
	return s.key("TOKEN", value)
}

// yaml is the file of the step.
func (s *curlStep) yaml(id string) (string, error) {
	with, err := s.inputs()
	if err != nil {
		return "", err
	}
	fail := yamlnode.Text("true")
	fail.Tag = "!!bool"
	fail.LineComment = "an answer such as 404 or 500 stops the run at this step"
	with.Content = append(with.Content, yamlnode.Text("failOnError"), fail)
	component := yamlnode.Map(
		yamlnode.Pair{Name: "name", Value: yamlnode.Text("http_request")}, yamlnode.Pair{Name: "with", Value: with})
	doc := yamlnode.Map(
		yamlnode.Pair{Name: "actionId", Value: yamlnode.Text(id)},
		yamlnode.Pair{Name: "name", Value: yamlnode.Text(s.title())},
		yamlnode.Pair{Name: "component", Value: component})
	return yamlnode.Write(doc)
}

// inputs is the with: of the step.
func (s *curlStep) inputs() (*yaml.Node, error) {
	r := s.req
	with := yamlnode.Map()
	add := func(name string, value *yaml.Node) {
		empty := len(value.Content) == 0 && (value.Kind != yaml.ScalarNode || value.Value == "")
		if !empty {
			with.Content = append(with.Content, yamlnode.Text(name), value)
		}
	}
	if r.Method != http.MethodGet {
		add("method", yamlnode.Text(r.Method))
	}
	add("url", yamlnode.Text(s.address()))
	add("query", s.fieldsNode(r.Query))
	add("headers", s.headers())
	fromQuery := s.example
	s.example = ""
	body, err := s.body()
	if err != nil {
		return nil, err
	}
	s.example = cmp.Or(s.example, fromQuery)
	add("data", body)
	add("files", s.fieldsNode(r.Files))
	add("saveTo", yamlnode.Text(r.SaveTo))
	if r.Seconds != "" {
		add("timeout", yamlnode.Text(r.Seconds+"s"))
	}
	if r.Retry > 0 {
		add("retry", yamlnode.Map(yamlnode.Pair{Name: "maxAttempts", Value: yamlnode.Int(r.Retry + 1)}))
	}
	add("tls", s.tls())
	return with, nil
}

// headers are the headers of the request. The login of -u is one of them.
func (s *curlStep) headers() *yaml.Node {
	out := yamlnode.Map()
	add := func(name, value string) {
		out.Content = append(out.Content, yamlnode.Text(name), yamlnode.Text(value))
	}
	if s.req.Login != "" {
		login := s.key("LOGIN", s.req.Login)
		if s.real {
			login = "Basic " + base64.StdEncoding.EncodeToString([]byte(login))
		} else {
			login = strings.Replace(strings.Replace(login, "{{ ", "Basic {{ toBase64(", 1), " }}", ") }}", 1)
		}
		add("Authorization", login)
	}
	for _, h := range s.req.Headers {
		switch {
		case !strings.EqualFold(h.Name, "authorization"):
			add(h.Name, s.named(h.Name, h.Value))
		case s.req.Login == "":
			add(h.Name, s.authorization(h.Value))
		}
	}
	return out
}

// tls are the settings for the certificate of the service.
func (s *curlStep) tls() *yaml.Node {
	r, out := s.req, yamlnode.Map()
	if r.Insecure {
		out.Content = append(out.Content, yamlnode.Text("insecureSkipVerify"), yamlnode.Bool(true))
	}
	for _, f := range []curlcmd.Field{
		{Name: "certFile", Value: r.CertFile}, {Name: "keyFile", Value: r.KeyFile}, {Name: "caFile", Value: r.CAFile},
	} {
		if f.Value != "" {
			out.Content = append(out.Content, yamlnode.Text(f.Name), yamlnode.Text(f.Value))
		}
	}
	return out
}

// address is the address with a field of the request for each {id} or :id.
func (s *curlStep) address() string {
	s.fields = nil
	host := strings.Index(s.req.URL, "://") + len("://")
	rest := rePathHole.ReplaceAllStringFunc(s.req.URL[host:], func(m string) string {
		part := rePathHole.FindStringSubmatch(m)
		name := strings.ReplaceAll(part[1]+part[2], "-", "_")
		s.fields = append(s.fields, name)
		return "/{{ get('" + name + "') }}"
	})
	return s.text(s.req.URL[:host] + rest)
}

// body is the data of the step: the value of a JSON body, the fields of a
// form, or the text.
func (s *curlStep) body() (*yaml.Node, error) {
	r := s.req
	if len(r.Form) > 0 {
		return s.fieldsNode(r.Form), nil
	}
	if r.Body == "" {
		return yamlnode.Map(), nil
	}
	if t := strings.TrimSpace(r.Body); strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[") {
		node, err := yamlnode.JSON(t)
		if err == nil {
			s.walkBody("", node)
			return node, nil
		}
		if strings.Contains(strings.ToLower(r.Header("Content-Type")), "json") {
			return nil, fmt.Errorf("the body of the command is not JSON: %w. "+
				"Put single quotes around the value of -d, "+
				"or paste the command when kdeps add curl asks for it", err)
		}
	}
	if fields := r.BodyFields(); fields != nil {
		return s.fieldsNode(fields), nil
	}
	return yamlnode.Text(s.text(r.Body)), nil
}

// fieldsNode is a mapping of fields; a name that is there more than once has a list.
func (s *curlStep) fieldsNode(fields []curlcmd.Field) *yaml.Node {
	out := yamlnode.Map()
	at := map[string]*yaml.Node{}
	for _, f := range fields {
		value := s.named(f.Name, f.Value)
		node := yamlnode.Text(value)
		if reNumber.MatchString(value) {
			node.Tag = "!!int"
		}
		switch have := at[f.Name]; {
		case have == nil:
			at[f.Name] = node
			out.Content = append(out.Content, yamlnode.Text(f.Name), node)
			s.showExample(f.Name, value)
		case have.Kind == yaml.SequenceNode:
			have.Content = append(have.Content, node)
		default:
			first := *have
			*have = yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{&first, node}}
		}
	}
	return out
}

// walkBody reads the keys and the shell variables in the texts of a JSON body.
func (s *curlStep) walkBody(name string, node *yaml.Node) {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag == "!!str" {
			*node = *yamlnode.Text(s.named(name, node.Value))
			s.showExample(name, node.Value)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			s.walkBody(node.Content[i].Value, node.Content[i+1])
		}
	case yaml.SequenceNode:
		for _, item := range node.Content {
			s.walkBody("", item)
		}
	case yaml.DocumentNode, yaml.AliasNode:
	}
}

// showExample takes the first field with a fixed text as the example of
// printNext.
func (s *curlStep) showExample(name, value string) {
	if s.example == "" && fieldName.MatchString(name) && !strings.Contains(value, "{{") {
		s.example = name + `: "{{ get('` + name + `') }}"`
	}
}

var fieldName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// saveKeys adds the keys that the command has to .env.
func (s *curlStep) saveKeys(w io.Writer, dir string) error {
	for _, k := range s.keys {
		switch {
		case k.value == "":
		case s.env[k.name] == k.value:
			fmt.Fprintln(w, notices.Text("add.curl.kept", "name", k.name))
		default:
			if err := appendDotEnv(dir, k.name, k.value); err != nil {
				return err
			}
			s.saved = true
			fmt.Fprintln(w, notices.Text("add.curl.saved", "name", k.name))
		}
	}
	return nil
}
