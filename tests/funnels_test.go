package tests_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/titpetric/oida"
	"github.com/titpetric/oida/model"
	"github.com/titpetric/oida/tests"
)

// TestFunnelsUnderMount records a session and reads the funnel through the
// mounted front end.
func TestFunnelsUnderMount(t *testing.T) {
	handler, tracer := tests.NewServerWithTracer(t)
	server := httptest.NewServer(handler)
	defer server.Close()

	session := "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	base := time.Now().UnixMilli() - 2000
	for i, step := range []string{"article:read", "user:login"} {
		_, err := tracer.Record(context.Background(), oida.Transaction{
			SessionID: session,
			Name:      "pageload /" + step,
			StartedAt: float64(base + int64(i)*1000),
			Duration:  10,
			Attributes: oida.Attributes{
				oida.AttrFunnelStep: step,
			},
			HTTP: &model.HTTPInfo{Method: "GET", URI: "/" + step, Host: "example.com"},
		})
		if err != nil {
			t.Fatalf("record %s: %v", step, err)
		}
	}

	response, err := server.Client().Get(server.URL + tests.Path + "/funnels?format=json")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("the route answered %d", response.StatusCode)
	}

	var funnel oida.Funnel
	if err := json.NewDecoder(response.Body).Decode(&funnel); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if funnel.Sessions != 1 || len(funnel.Edges) != 1 {
		t.Fatalf("unexpected funnel: %+v", funnel)
	}
	if funnel.Edges[0].From != "article:read" || funnel.Edges[0].To != "user:login" {
		t.Fatalf("unexpected edge: %+v", funnel.Edges[0])
	}
}

// TestFunnelsFromCollectedBrowserEvents posts pageload and click transactions
// through /collect, then reads the edge in JSON, HTML and text. The explicit
// funnel.from overrides the previous step, and two sessions share one edge.
func TestFunnelsFromCollectedBrowserEvents(t *testing.T) {
	opts := oida.NewOptions("oida-tests")
	opts.Enabled = true
	opts.ReadEnv = false
	opts.Path = tests.Path
	opts.RingBufferSize = 64
	opts.SampleRate = 100
	opts.RefreshInterval = 0
	opts.Collect = true
	tracer, err := oida.New(opts)
	if err != nil {
		t.Fatalf("oida.New: %v", err)
	}
	server := httptest.NewServer(tracer)
	defer server.Close()

	base := time.Now().Add(-3 * time.Second).UnixMilli()
	type tx struct {
		SessionID  string            `json:"session_id"`
		TraceID    string            `json:"trace_id"`
		SpanID     string            `json:"span_id"`
		Name       string            `json:"name"`
		Kind       string            `json:"kind"`
		StartedAt  float64           `json:"started_at"`
		Duration   float64           `json:"duration_ms"`
		Attributes map[string]string `json:"attributes"`
		HTTP       map[string]any    `json:"http"`
	}
	httpAt := func(route, host string) map[string]any {
		return map[string]any{"method": "GET", "uri": route, "host": host, "status": 200}
	}
	transactions := []tx{
		{"01ARZ3NDEKTSV4RRFFQ69G5FAV", "00112233445566778899aabbccddeeff", "aaaaaaaaaaaaaaaa", "pageload /article", "browser", float64(base), 10, map[string]string{"funnel.step": "article:read"}, httpAt("/article", "example.com")},
		{"01ARZ3NDEKTSV4RRFFQ69G5FAV", "10112233445566778899aabbccddeeff", "bbbbbbbbbbbbbbbb", "click login", "browser", float64(base + 1000), 10, map[string]string{"funnel.step": "user:login"}, httpAt("/login", "example.com")},
		{"01ARZ3NDEKTSV4RRFFQ69G5FAW", "20112233445566778899aabbccddeeff", "cccccccccccccccc", "pageload /article", "browser", float64(base + 2000), 10, map[string]string{"funnel.step": "article:read"}, httpAt("/article", "example.com")},
		{"01ARZ3NDEKTSV4RRFFQ69G5FAW", "30112233445566778899aabbccddeeff", "dddddddddddddddd", "click noise", "browser", float64(base + 3000), 10, map[string]string{"funnel.step": "noise:step"}, httpAt("/noise", "example.com")},
		{"01ARZ3NDEKTSV4RRFFQ69G5FAW", "40112233445566778899aabbccddeeff", "eeeeeeeeeeeeeeee", "click login", "browser", float64(base + 4000), 10, map[string]string{"funnel.step": "user:login", "funnel.from": "article:read"}, httpAt("/login", "example.com")},
	}
	body, err := json.Marshal(map[string]any{"transactions": transactions})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	response, err := server.Client().Post(server.URL+tests.Path+"/collect", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("collect answered %d", response.StatusCode)
	}

	response, err = server.Client().Get(server.URL + tests.Path + "/funnels?format=json")
	if err != nil {
		t.Fatalf("get checks: %v", err)
	}
	defer response.Body.Close()
	var funnel oida.Funnel
	if err := json.NewDecoder(response.Body).Decode(&funnel); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if funnel.Sessions != 2 || len(funnel.Edges) != 2 {
		t.Fatalf("unexpected funnel: %+v", funnel)
	}
	edges := map[string]oida.FunnelEdge{}
	for _, edge := range funnel.Edges {
		edges[edge.From+"->"+edge.To] = edge
	}
	edge, ok := edges["article:read->user:login"]
	if !ok || edge.Count != 2 || edge.Sessions != 2 {
		t.Fatalf("unexpected article:read to user:login edge: %+v", funnel.Edges)
	}
	if _, ok := edges["noise:step->user:login"]; ok {
		t.Fatalf("funnel.from did not override the previous step: %+v", funnel.Edges)
	}

	for _, target := range []string{"/funnels", "/funnels?format=text"} {
		response, err := server.Client().Get(server.URL + tests.Path + target)
		if err != nil {
			t.Fatalf("get %s: %v", target, err)
		}
		body, _ := io.ReadAll(response.Body)
		response.Body.Close()
		if target == "/funnels" {
			if !strings.Contains(string(body), "article:read") || !strings.Contains(string(body), "user:login") {
				t.Fatalf("HTML funnel is missing the edge: %s", body)
			}
		} else if !strings.Contains(string(body), "2 sessions") || !strings.Contains(string(body), "article:read") {
			t.Fatalf("text funnel is missing the edge: %s", body)
		}
	}
}
