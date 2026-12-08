package libtest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/runpod/go-sdk/v2/lib/pods"
	"github.com/runpod/go-sdk/v2/lib/types"
)

// The behaviour every generated Parse<Operation>Result shares, pinned once on
// Pods.GetPod rather than in every row. These are the traps a caller writing
// error handling has to know about, so a generator bump that changes one of
// them must show up as a failure here.

func getPod(t *testing.T, r reply, header http.Header) (*pods.GetPodResult, error) {
	t.Helper()
	client, received := stubWithHeaders(t, r, header)
	result, err := client.Pods.GetPodWithResponse(t.Context(), "p1")
	if err != nil {
		return result, err
	}
	<-received
	return result, err
}

func TestAResponseWithoutAJSONContentTypeFillsNoTypedField(t *testing.T) {
	// A proxy's HTML error page, or a JSON body served without its header:
	// the parser picks a typed field by Content-Type, so neither decodes, and
	// the status and body are only on HTTPResponse and Body.
	for _, tc := range []struct {
		reply
		header http.Header
		want   string
	}{
		{reply{http.StatusBadGateway, "text/html", "<html>bad gateway</html>"}, nil, "HeadersDefault"},
		// A nil value stops net/http sniffing a Content-Type from the body.
		{reply{http.StatusOK, "", `{"id":"p1"}`}, http.Header{"Content-Type": nil}, "Headers200"},
	} {
		r := tc.reply
		result, err := getPod(t, r, tc.header)
		if err != nil {
			t.Fatalf("status %d: %v", r.status, err)
		}
		if fields := populated(result); fields != tc.want {
			t.Errorf("status %d %q fills %q, want only %s", r.status, r.contentType, fields, tc.want)
		}
		if result.HTTPResponse.StatusCode != r.status || string(result.Body) != r.body {
			t.Errorf("status %d: result lost the status or body: %d %q", r.status, result.HTTPResponse.StatusCode, result.Body)
		}
	}
}

func TestAJSONBodyThatDoesNotDecodeLosesTheStatus(t *testing.T) {
	// The parser returns the decode error and no result, so a caller cannot
	// tell which status the body came with.
	result, err := getPod(t, reply{http.StatusNotFound, "application/problem+json", `{"status":"not a number"}`}, nil)
	if err == nil {
		t.Fatalf("err = nil, result fills %q; want a decode error", populated(result))
	}
	if result != nil {
		t.Errorf("result = %+v alongside the error, want nil", result)
	}
}

func TestAnUndeclaredSuccessStatusDecodesAsAProblem(t *testing.T) {
	// GetPod declares only 200 as a success, so any other JSON status falls
	// through to the default response, which the spec types as a problem.
	result, err := getPod(t, reply{http.StatusAccepted, "application/json", `{"id":"p1"}`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fields := populated(result); fields != "ApplicationproblemJSONDefault HeadersDefault" {
		t.Errorf("202 fills %q, want ApplicationproblemJSONDefault HeadersDefault", fields)
	}
}

func TestA401ParsesItsHeadersAsDefault(t *testing.T) {
	// 401 has its own body field but no headers of its own, so its rate-limit
	// headers are in HeadersDefault, not a Headers401.
	result, err := getPod(t, reply{http.StatusUnauthorized, "application/problem+json", `{"status":401}`}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fields := populated(result); fields != "ApplicationproblemJSON401 HeadersDefault" {
		t.Errorf("401 fills %q, want ApplicationproblemJSON401 HeadersDefault", fields)
	}
}

func TestA429ParsesRetryAfter(t *testing.T) {
	client, received := stubWithHeaders(t, reply{http.StatusTooManyRequests, "application/problem+json", `{"status":429}`},
		http.Header{"Retry-After": {"7"}, "Ratelimit": {`"default";r=0;t=7`}})
	result, err := client.Pods.GetPodWithResponse(t.Context(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	<-received
	if result.ApplicationproblemJSON429 == nil || result.Headers429 == nil {
		t.Fatalf("429 fills %q, want ApplicationproblemJSON429 Headers429", populated(result))
	}
	if got := result.Headers429.RetryAfter; got == nil || *got != 7 {
		t.Errorf("Headers429.RetryAfter = %v, want 7", got)
	}
	if got := result.Headers429.RateLimit; got == nil || *got != `"default";r=0;t=7` {
		t.Errorf("Headers429.RateLimit = %v, want the header verbatim", got)
	}
}

func TestReplyFieldsSurviveDecoding(t *testing.T) {
	// The success check elsewhere only sees that JSON200 is non-nil, so a
	// response type whose json tag was renamed would decode to a zero value
	// without any row noticing. decodedReply compares the reply's fields with
	// what the typed result holds.
	r := reply{http.StatusOK, "application/json", `{"id":"p1","name":"n","cost":0.5}`}
	result, err := getPod(t, r, responseHeaders())
	if err != nil {
		t.Fatal(err)
	}
	if lost := decodedReply(t, result, r); lost != "" {
		t.Errorf("a faithful decode reports %q, want nothing", lost)
	}

	renamed := reply{http.StatusOK, "application/json", `{"podId":"p1"}`}
	lost := decodedReply(t, &pods.GetPodResult{JSON200: &types.Pod{Id: "p1"}}, renamed)
	if !strings.Contains(lost, "podId") {
		t.Errorf("a field the type does not carry reports %q, want it to name podId", lost)
	}
}
