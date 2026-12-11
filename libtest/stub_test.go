package libtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	runpod "github.com/runpod/go-sdk/v2"
	"github.com/runpod/go-sdk/v2/lib/signup"
)

// clients is everything a row can call: the runpod.Client areas, reached
// through embedding, and the signup client, which is not part of runpod.Client
// because its operations declare no security.
type clients struct {
	*runpod.Client
	Signup *signup.ClientWithResponses
}

// operation pins what one generated operation puts on the wire and how its
// response is mapped back. Every string is a literal a regeneration has to
// match; a deliberate change edits the row in the same PR as the spec change.
type operation struct {
	// name is the client method without its WithResponse suffix, e.g.
	// "ListPods". TestEveryOperationHasARow matches it against the client.
	name string
	call func(context.Context, *clients) (any, error)
	// reply is the success response the stub answers the call with.
	reply reply
	// anonymous is set when the operation declares no security, so no
	// Authorization header may be sent.
	anonymous bool

	// request is the method, the escaped path and the query sorted by name.
	request string
	// headers are the header parameters the operation sends, "Name: value"
	// sorted and joined with "; ".
	headers string
	// body is the request body as canonical JSON (keys sorted); "" for none.
	body string

	// success names the result fields reply fills, e.g. "Headers200 JSON200".
	success string
	// errors lists the statuses the parser gives their own
	// ApplicationproblemJSON<status> field, e.g. "401 403 429". Every other
	// status must land in ApplicationproblemJSONDefault.
	errors string
	// successHeaders names the response-header fields the success reply
	// binds on its HeadersNNN result field. "" means the common pair,
	// "RateLimit RateLimitPolicy"; "-" means none.
	successHeaders string
	// bareStatuses lists the error statuses, among the probes, whose response
	// binds no header field because the spec declares none for them. Every
	// other probe binds RateLimit and RateLimitPolicy, plus RetryAfter on 429.
	bareStatuses string
	// retryAfterStatuses lists error statuses, besides 429 (always expected),
	// whose spec response also declares Retry-After, so the parser binds
	// RetryAfter for them.
	retryAfterStatuses string
}

// reply is what the stub answers with.
type reply struct {
	status      int
	contentType string
	body        string
}

// exchange is the request the stub received, rendered the way operation pins it.
type exchange struct {
	request     string
	headers     string
	body        string
	contentType string
	auth        string
}

// testOperations runs each row as a subtest: one call against the success
// reply to check the request and the success mapping, then one call per
// probe status to check the error mapping.
func testOperations(t *testing.T, operations []operation) {
	t.Helper()
	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			t.Parallel()

			client, received := stubWithHeaders(t, op.reply, responseHeaders())
			result, err := op.call(t.Context(), client)
			if err != nil {
				t.Fatalf("call: %v", err)
			}
			got := <-received

			if name := reflect.TypeOf(result).Elem().Name(); name != op.name+"Result" {
				t.Fatalf("row calls an operation returning %s, want %sResult", name, op.name)
			}
			if got.request != op.request {
				t.Errorf("request\n got: %s\nwant: %s", got.request, op.request)
			}
			if got.headers != op.headers {
				t.Errorf("header parameters\n got: %s\nwant: %s", got.headers, op.headers)
			}
			if got.body != op.body {
				t.Errorf("body\n got: %s\nwant: %s", got.body, op.body)
			}
			wantType := ""
			if op.body != "" {
				wantType = "application/json"
			}
			if got.contentType != wantType {
				t.Errorf("Content-Type = %q, want %q", got.contentType, wantType)
			}
			wantAuth := "Bearer test-key"
			if op.anonymous {
				wantAuth = ""
			}
			if got.auth != wantAuth {
				t.Errorf("Authorization = %q, want %q", got.auth, wantAuth)
			}
			if fields := populated(result); fields != op.success {
				t.Errorf("success reply fills\n got: %s\nwant: %s", fields, op.success)
			}
			if lost := decodedReply(t, result, op.reply); lost != "" {
				t.Error(lost)
			}

			wantHeaders := op.successHeaders
			switch wantHeaders {
			case "":
				wantHeaders = "RateLimit RateLimitPolicy"
			case "-":
				wantHeaders = ""
			}
			if bound := boundHeaders(t, result, op.reply.status); bound != wantHeaders {
				t.Errorf("response headers bound for the %d reply\n got: %s\nwant: %s", op.reply.status, bound, wantHeaders)
			}

			if dedicated := errorMapping(t, op, result); dedicated != op.errors {
				t.Errorf("statuses with their own problem field\n got: %s\nwant: %s", dedicated, op.errors)
			}
		})
	}
}

// stubWithHeaders starts a server that answers once with r, plus the response
// headers in header beyond Content-Type, and hands back the one request it
// received. The channel is all the handler goroutine shares with the test, so
// there is nothing for -race to flag, and a second request (a retry, a
// redirect) fails the test instead of being served.
func stubWithHeaders(t *testing.T, r reply, header http.Header) (*clients, <-chan exchange) {
	t.Helper()
	received := make(chan exchange, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		raw, err := io.ReadAll(req.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		got := exchange{
			request:     req.Method + " " + req.URL.EscapedPath() + canonicalQuery(t, req.URL.RawQuery),
			headers:     headerParameters(req.Header),
			body:        canonicalJSON(t, raw),
			contentType: req.Header.Get("Content-Type"),
			auth:        req.Header.Get("Authorization"),
		}
		select {
		case received <- got:
		default:
			t.Errorf("unexpected second request: %s", got.request)
		}
		for name, values := range header {
			w.Header()[name] = values
		}
		if r.contentType != "" {
			w.Header().Set("Content-Type", r.contentType)
		}
		w.WriteHeader(r.status)
		_, _ = io.WriteString(w, r.body)
	}))
	t.Cleanup(srv.Close)

	// srv.Client has no retry transport, so a 429 or a 5xx reaches the
	// generated parser once and at once. Retrying is transport/'s behaviour
	// and is tested there.
	client, err := runpod.New(runpod.WithAPIKey("test-key"), runpod.WithBaseURL(srv.URL),
		runpod.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	// Generated paths start with /v2, so the signup client takes the host alone.
	anonymous, err := signup.NewClientWithResponses(srv.URL, signup.WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}
	return &clients{Client: client, Signup: anonymous}, received
}

// canonicalQuery sorts the query's key=value pairs by parameter name and
// keeps their bytes as sent. A reorder in the spec is not a behaviour change;
// a renamed parameter or a new value encoding is, including the difference
// between include=a,b (explode: false) and include=a&include=b. The sort is
// stable, so repeated values keep their order.
func canonicalQuery(t *testing.T, raw string) string {
	if raw == "" {
		return ""
	}
	if _, err := url.ParseQuery(raw); err != nil {
		t.Errorf("query %q does not parse: %v", raw, err)
	}
	pairs := strings.Split(raw, "&")
	key := func(pair string) string { k, _, _ := strings.Cut(pair, "="); return k }
	slices.SortStableFunc(pairs, func(a, b string) int { return strings.Compare(key(a), key(b)) })
	return "?" + strings.Join(pairs, "&")
}

func canonicalJSON(t *testing.T, raw []byte) string {
	if len(bytes.TrimSpace(raw)) == 0 {
		return ""
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Errorf("request body is not JSON: %v: %s", err, raw)
		return string(raw)
	}
	canonical, err := json.Marshal(v) // map keys marshal sorted
	if err != nil {
		t.Errorf("re-encode request body: %v", err)
	}
	return string(canonical)
}

// transportHeaders are on every request, set by net/http or by runpod.New, so
// they say nothing about an operation. runpod.New sets Accept per path, and
// runpod_test.go pins it.
var transportHeaders = []string{"Accept", "Accept-Encoding", "Authorization", "Content-Length", "Content-Type", "User-Agent"}

func headerParameters(h http.Header) string {
	var params []string
	for name, values := range h {
		if !slices.Contains(transportHeaders, name) {
			params = append(params, name+": "+strings.Join(values, ","))
		}
	}
	sort.Strings(params)
	return strings.Join(params, "; ")
}

// populated names the response fields a result carries, sorted. Body and
// HTTPResponse are set on every result and are left out.
func populated(result any) string {
	v := reflect.ValueOf(result).Elem()
	var fields []string
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		if name == "Body" || name == "HTTPResponse" {
			continue
		}
		if f := v.Field(i); f.Kind() == reflect.Pointer && !f.IsNil() {
			fields = append(fields, name)
		}
	}
	sort.Strings(fields)
	return strings.Join(fields, " ")
}

// baseProbes are the error statuses every operation is driven with: each
// status the spec declares on any operation, plus 500, which none declares.
var baseProbes = []int{400, 401, 403, 404, 409, 413, 422, 429, 500, 502, 503, 504}

var problemField = regexp.MustCompile(`^ApplicationproblemJSON(\d{3})$`)

// probes adds to baseProbes any status the result type has a field for, so a
// status the spec starts declaring is probed, and so pinned, without anyone
// remembering to extend the list.
func probes(result any) []int {
	statuses := slices.Clone(baseProbes)
	typ := reflect.TypeOf(result).Elem()
	for i := range typ.NumField() {
		if m := problemField.FindStringSubmatch(typ.Field(i).Name); m != nil {
			status, _ := strconv.Atoi(m[1])
			if !slices.Contains(statuses, status) {
				statuses = append(statuses, status)
			}
		}
	}
	sort.Ints(statuses)
	return statuses
}

// errorMapping answers op's call with each probe status and reports the ones
// that land in a dedicated problem field. A status that lands nowhere, or in
// a field other than its own or Default, is a failure on its own.
func errorMapping(t *testing.T, op operation, success any) string {
	t.Helper()
	var dedicated []string
	for _, status := range probes(success) {
		code := strconv.Itoa(status)
		client, received := stubWithHeaders(t, reply{
			status:      status,
			contentType: "application/problem+json",
			body:        `{"title":"probe","status":` + code + `,"detail":"probe"}`,
		}, responseHeaders())
		result, err := op.call(t.Context(), client)
		if err != nil {
			t.Errorf("status %d: %v", status, err)
			continue
		}
		<-received
		wantHeaders := "RateLimit RateLimitPolicy"
		if status == http.StatusTooManyRequests || slices.Contains(strings.Fields(op.retryAfterStatuses), code) {
			wantHeaders += " RetryAfter"
		}
		if slices.Contains(strings.Fields(op.bareStatuses), code) {
			wantHeaders = ""
		}
		if bound := boundHeaders(t, result, status); bound != wantHeaders {
			t.Errorf("response headers bound for status %d\n got: %s\nwant: %s", status, bound, wantHeaders)
		}
		fields := strings.Fields(populated(result))
		switch {
		case slices.Contains(fields, "ApplicationproblemJSON"+code):
			dedicated = append(dedicated, code)
		case !slices.Contains(fields, "ApplicationproblemJSONDefault"):
			t.Errorf("status %d fills %q: neither ApplicationproblemJSON%s nor ApplicationproblemJSONDefault", status, fields, code)
		}
	}
	return strings.Join(dedicated, " ")
}

// sentHeaders are every response header any operation declares, with the
// value each field must come back with. The stub sends all of them on every
// reply, so which ones a result binds shows which the spec declares for that
// status, and a field that parses the wrong value (a renamed header, a changed
// type) shows up as a value mismatch.
var sentHeaders = []struct {
	header, field string
	value         any
}{
	{"RateLimit", "RateLimit", `"default";r=5;t=60`},
	{"RateLimit-Policy", "RateLimitPolicy", `"default";q=10;w=60`},
	{"Retry-After", "RetryAfter", 7},
	{"Cache-Control", "CacheControl", "no-cache"},
	{"Connection", "Connection", "keep-alive"},
	{"X-Accel-Buffering", "XAccelBuffering", "no"},
	{"Location", "Location", "/v2/queued-pods/q1"},
}

func responseHeaders() http.Header {
	h := http.Header{}
	for _, s := range sentHeaders {
		h.Set(s.header, fmt.Sprint(s.value))
	}
	return h
}

// boundHeaders names the header fields the parser bound for status, sorted.
// The parser fills Headers<status> when the spec declares headers for that
// status and HeadersDefault otherwise (a status with none declared and no
// default declaring any binds nothing). Each bound field's value is checked
// against what sentHeaders sent.
func boundHeaders(t *testing.T, result any, status int) string {
	t.Helper()
	v := reflect.ValueOf(result).Elem()
	field := v.FieldByName("Headers" + strconv.Itoa(status))
	if !field.IsValid() || field.IsNil() {
		field = v.FieldByName("HeadersDefault")
	}
	if !field.IsValid() || field.IsNil() {
		return ""
	}
	headers := field.Elem()
	var names []string
	for i := range headers.NumField() {
		f := headers.Field(i)
		// A header the spec marks required is generated as a plain string,
		// not a pointer; it is bound when non-empty.
		if f.Kind() == reflect.String {
			if f.String() == "" {
				continue
			}
			f = f.Addr()
		} else if f.IsNil() {
			continue
		}
		name := headers.Type().Field(i).Name
		names = append(names, name)
		i := slices.IndexFunc(sentHeaders, func(s struct {
			header, field string
			value         any
		}) bool {
			return s.field == name
		})
		if i < 0 {
			t.Errorf("status %d binds header field %s, which sentHeaders does not send; add it", status, name)
			continue
		}
		if got, want := fmt.Sprint(f.Elem().Interface()), fmt.Sprint(sentHeaders[i].value); got != want {
			t.Errorf("status %d: %s = %q, want %q", status, name, got, want)
		}
	}
	sort.Strings(names)
	return strings.Join(names, " ")
}

// decodedReply checks that what the stub sent survived into the typed result.
// For a JSON reply it re-marshals the result's JSON<status> field and
// reports the first key path of the reply that is missing from it or holds a
// different value, or "" when there is none. A subset check, not equality:
// required fields without omitempty marshal as zero values the minimal reply
// leaves out. Without it a renamed json tag leaves the field zero and every
// other check still passes.
func decodedReply(t *testing.T, result any, r reply) string {
	t.Helper()
	if !strings.Contains(r.contentType, "json") {
		return ""
	}
	field := reflect.ValueOf(result).Elem().FieldByName("JSON" + strconv.Itoa(r.status))
	if !field.IsValid() || field.IsNil() {
		return fmt.Sprintf("reply field JSON%d: the result has no such field set", r.status)
	}
	var sent, decoded any
	if err := json.Unmarshal([]byte(r.body), &sent); err != nil {
		t.Errorf("reply body is not JSON: %v", err)
		return ""
	}
	remarshalled, err := json.Marshal(field.Interface())
	if err != nil {
		t.Errorf("re-encode the decoded reply: %v", err)
		return ""
	}
	if err := json.Unmarshal(remarshalled, &decoded); err != nil {
		t.Errorf("decode the re-encoded reply: %v", err)
		return ""
	}
	path, sentValue, decodedValue := firstLost("", sent, decoded)
	if path == "" {
		return ""
	}
	return fmt.Sprintf("reply field %s did not survive decoding: sent %v, decoded %v", path, sentValue, decodedValue)
}

// firstLost walks sent and returns the first path where decoded lacks it or
// holds another value. Objects are compared key by key, arrays by index.
func firstLost(path string, sent, decoded any) (string, any, any) {
	switch s := sent.(type) {
	case map[string]any:
		d, _ := decoded.(map[string]any)
		for _, key := range slices.Sorted(maps.Keys(s)) {
			at := key
			if path != "" {
				at = path + "." + key
			}
			dv, ok := d[key]
			if !ok {
				return at, s[key], nil
			}
			if p, sv, dv := firstLost(at, s[key], dv); p != "" {
				return p, sv, dv
			}
		}
	case []any:
		d, _ := decoded.([]any)
		for i, element := range s {
			at := fmt.Sprintf("%s[%d]", path, i)
			if i >= len(d) {
				return at, element, nil
			}
			if p, sv, dv := firstLost(at, element, d[i]); p != "" {
				return p, sv, dv
			}
		}
	default:
		if !reflect.DeepEqual(sent, decoded) {
			return path, sent, decoded
		}
	}
	return "", nil, nil
}
