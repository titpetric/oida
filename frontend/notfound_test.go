package frontend_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestNotFound answers a missing page in every representation.
func TestNotFound(t *testing.T) {
	tracer := funnelTracer(t)
	server := httptest.NewServer(tracer)
	defer server.Close()

	cases := []struct {
		path string
		want string
	}{
		{"/debug/oida/missing", "Back to the dashboard"},
		{"/debug/oida/missing?format=json", "not found"},
		{"/debug/oida/missing?format=text", "not found:"},
	}
	for _, tc := range cases {
		response, err := server.Client().Get(server.URL + tc.path)
		if err != nil {
			t.Fatalf("get %s: %v", tc.path, err)
		}
		body := readFunnelBody(t, response)
		response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("%s returned %d", tc.path, response.StatusCode)
		}
		if !strings.Contains(body, tc.want) {
			t.Fatalf("%s is missing %q: %s", tc.path, tc.want, body)
		}
	}
}
