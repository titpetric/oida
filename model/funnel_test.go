package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// funnelTrace returns one transactional step of a session.
func funnelTrace(id, session, step, from string, at time.Time) Trace {
	attributes := Attributes{AttrFunnelStep: step}
	if from != "" {
		attributes[AttrFunnelFrom] = from
	}
	return Trace{
		ID:         id,
		TraceID:    session,
		SessionID:  session,
		Name:       step,
		StartedAt:  at,
		Attributes: attributes,
		HTTP:       &HTTPInfo{Method: "GET", URI: "/" + step, Host: "example.com"},
	}
}

// TestFunnelEdgeJSONNames keeps the edge durations on the API's _ns spelling.
func TestFunnelEdgeJSONNames(t *testing.T) {
	data, err := json.Marshal(FunnelEdge{
		From: "article:read", To: "user:login",
		AverageDuration: time.Second, MedianDuration: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, want := range []string{`"average_duration_ns":1000000000`, `"median_duration_ns":2000000000`} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("JSON is missing %s: %s", want, data)
		}
	}
}

// TestBuildFunnel infers the transition between adjacent steps.
func TestBuildFunnel(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-a", "user:login", "", start.Add(2*time.Second)),
	}

	funnel := BuildFunnel(traces)
	if funnel.Sessions != 1 {
		t.Fatalf("recorded %d sessions", funnel.Sessions)
	}
	if len(funnel.Steps) != 2 || len(funnel.Edges) != 1 {
		t.Fatalf("unexpected graph: %+v", funnel)
	}
	edge := funnel.Edges[0]
	if edge.From != "article:read" || edge.To != "user:login" {
		t.Fatalf("unexpected edge: %+v", edge)
	}
	if edge.Count != 1 || edge.Sessions != 1 {
		t.Fatalf("unexpected edge counts: %+v", edge)
	}
	if edge.AverageDuration != 2*time.Second || edge.MedianDuration != 2*time.Second {
		t.Fatalf("unexpected edge durations: %+v", edge)
	}
	if funnel.Steps[0].Host != "example.com" || funnel.Steps[0].Route != "/article:read" {
		t.Fatalf("unexpected node place: %+v", funnel.Steps[0])
	}
}

// TestBuildFunnelExplicitFrom prefers the recorded predecessor.
func TestBuildFunnelExplicitFrom(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-a", "other", "", start.Add(time.Second)),
		funnelTrace("t3", "session-a", "user:login", "article:read", start.Add(2*time.Second)),
	}

	funnel := BuildFunnel(traces)
	if len(funnel.Edges) != 2 {
		t.Fatalf("unexpected edges: %+v", funnel.Edges)
	}
	var login FunnelEdge
	for _, edge := range funnel.Edges {
		if edge.To == "user:login" {
			login = edge
		}
	}
	if login.From != "article:read" {
		t.Fatalf("unexpected edge: %+v", login)
	}
}

// TestBuildFunnelCollapsesRepeats drops adjacent repeats of one step.
func TestBuildFunnelCollapsesRepeats(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-a", "article:read", "", start.Add(time.Second)),
		funnelTrace("t3", "session-a", "user:login", "", start.Add(2*time.Second)),
	}

	funnel := BuildFunnel(traces)
	if len(funnel.Edges) != 1 || funnel.Edges[0].From != "article:read" {
		t.Fatalf("unexpected edges: %+v", funnel.Edges)
	}
	for _, node := range funnel.Steps {
		if node.Name == "article:read" && node.Count != 1 {
			t.Fatalf("the repeated step counted twice: %+v", funnel.Steps)
		}
	}
}

// TestBuildFunnelSessions counts the sessions on every edge.
func TestBuildFunnelSessions(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-a", "user:login", "", start.Add(time.Second)),
		funnelTrace("t3", "session-b", "article:read", "", start.Add(2*time.Second)),
		funnelTrace("t4", "session-b", "user:login", "", start.Add(3*time.Second)),
	}

	funnel := BuildFunnel(traces)
	if funnel.Sessions != 2 {
		t.Fatalf("recorded %d sessions", funnel.Sessions)
	}
	if len(funnel.Edges) != 1 || funnel.Edges[0].Sessions != 2 || funnel.Edges[0].Count != 2 {
		t.Fatalf("unexpected edge: %+v", funnel.Edges)
	}
	if funnel.Steps[0].Sessions != 2 {
		t.Fatalf("unexpected node: %+v", funnel.Steps[0])
	}
}

// TestBuildFunnelFallsBackToTraceID groups a trace with no session by its
// trace identifier.
func TestBuildFunnelFallsBackToTraceID(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	first := funnelTrace("t1", "", "article:read", "", start)
	first.TraceID = "trace-a"
	second := funnelTrace("t2", "", "user:login", "", start.Add(time.Second))
	second.TraceID = "trace-a"

	funnel := BuildFunnel([]Trace{first, second})
	if funnel.Sessions != 1 || len(funnel.Edges) != 1 {
		t.Fatalf("unexpected graph: %+v", funnel)
	}
}

// TestFunnelsNamesSessions reports which session each graph came from.
func TestFunnelsNamesSessions(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-b", "user:login", "", start.Add(time.Second)),
	}

	funnels := Funnels(traces)
	if len(funnels) != 2 {
		t.Fatalf("recorded %d funnels", len(funnels))
	}
	if funnels[0].Session != "session-b" || funnels[1].Session != "session-a" {
		t.Fatalf("unexpected sessions: %+v", funnels)
	}
}

// TestBuildFunnelReadsEventSpans takes the step from an event span.
func TestBuildFunnelReadsEventSpans(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	trace := Trace{
		ID:        "t1",
		TraceID:   "session-a",
		SessionID: "session-a",
		StartedAt: start,
		Spans: Spans{&Span{
			Kind:       KindEvent,
			Attributes: Attributes{AttrFunnelStep: "article:read"},
		}},
	}

	funnel := BuildFunnel([]Trace{trace})
	if len(funnel.Steps) != 1 || funnel.Steps[0].Name != "article:read" {
		t.Fatalf("unexpected steps: %+v", funnel.Steps)
	}
}

// TestBuildFunnelLateEventSpan orders a step at the span start, not the
// request start.
func TestBuildFunnelLateEventSpan(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	first := Trace{
		ID:        "t1",
		TraceID:   "session-a",
		SessionID: "session-a",
		StartedAt: start,
		Spans: Spans{&Span{
			Kind:       KindEvent,
			StartedAt:  start.Add(10 * time.Second),
			Attributes: Attributes{AttrFunnelStep: "article:read"},
		}},
	}
	second := funnelTrace("t2", "session-a", "user:login", "", start.Add(time.Second))

	funnel := BuildFunnel([]Trace{first, second})
	if len(funnel.Edges) != 1 {
		t.Fatalf("unexpected edges: %+v", funnel.Edges)
	}
	edge := funnel.Edges[0]
	if edge.From != "user:login" || edge.To != "article:read" {
		t.Fatalf("the late step was ordered at the request start: %+v", edge)
	}
}

// TestBuildFunnelSameMillisecond keeps a zero millisecond transition.
func TestBuildFunnelSameMillisecond(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-a", "user:login", "", start),
		funnelTrace("t3", "session-b", "article:read", "", start),
		funnelTrace("t4", "session-b", "user:login", "", start.Add(time.Second)),
	}

	funnel := BuildFunnel(traces)
	if len(funnel.Edges) != 1 {
		t.Fatalf("unexpected edges: %+v", funnel.Edges)
	}
	edge := funnel.Edges[0]
	if edge.Count != 2 || edge.AverageDuration != 500*time.Millisecond || edge.MedianDuration != 500*time.Millisecond {
		t.Fatalf("the same millisecond transition was dropped: %+v", edge)
	}
}

// TestBuildFunnelExplicitFromUnseen drops an edge whose predecessor was never
// recorded, so the JSON, table and DAG all carry the same transitions.
func TestBuildFunnelExplicitFromUnseen(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	trace := funnelTrace("t1", "session-a", "user:login", "landing", start)

	funnel := BuildFunnel([]Trace{trace})
	if len(funnel.Edges) != 0 {
		t.Fatalf("a phantom edge appeared: %+v", funnel.Edges)
	}
	if len(funnel.Steps) != 1 || funnel.Steps[0].Name != "user:login" {
		t.Fatalf("unexpected steps: %+v", funnel.Steps)
	}
}

// TestBuildFunnelMultipleEventSpans reads every KindEvent span in order.
func TestBuildFunnelMultipleEventSpans(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	trace := Trace{
		ID:        "t1",
		TraceID:   "session-a",
		SessionID: "session-a",
		StartedAt: start,
		Spans: Spans{
			&Span{Kind: KindEvent, StartedAt: start, Attributes: Attributes{AttrFunnelStep: "article:read"}},
			&Span{Kind: KindEvent, StartedAt: start.Add(time.Second), Attributes: Attributes{AttrFunnelStep: "user:login"}},
		},
	}

	funnel := BuildFunnel([]Trace{trace})
	if len(funnel.Steps) != 2 || len(funnel.Edges) != 1 {
		t.Fatalf("unexpected graph: %+v", funnel)
	}
	if edge := funnel.Edges[0]; edge.From != "article:read" || edge.To != "user:login" {
		t.Fatalf("unexpected edge: %+v", edge)
	}
}

// TestBuildFunnelSkipsOverlongStep ignores a step past the name limit.
func TestBuildFunnelSkipsOverlongStep(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	trace := funnelTrace("t1", "session-a", strings.Repeat("x", maxTransactionName+1), "", start)

	if funnel := BuildFunnel([]Trace{trace}); len(funnel.Steps) != 0 || len(funnel.Edges) != 0 {
		t.Fatalf("an overlong step appeared: %+v", funnel)
	}
}

// TestBuildFunnelTiesByInputOrder orders two steps recorded at the same
// moment by the order they arrived in.
func TestBuildFunnelTiesByInputOrder(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "checkout:start", "", start),
		funnelTrace("t2", "session-a", "checkout:done", "", start),
	}

	funnel := BuildFunnel(traces)
	if len(funnel.Edges) != 1 {
		t.Fatalf("unexpected edges: %+v", funnel.Edges)
	}
	edge := funnel.Edges[0]
	if edge.From != "checkout:start" || edge.To != "checkout:done" {
		t.Fatalf("a tie broke by name: %+v", edge)
	}
}

// TestBuildFunnelMedian keeps the middle transition time.
func TestBuildFunnelMedian(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	var traces []Trace
	for i, delta := range []time.Duration{time.Second, 2 * time.Second, 3 * time.Second} {
		session := string(rune('a' + i))
		traces = append(traces,
			funnelTrace("t"+session+"1", session, "article:read", "", start),
			funnelTrace("t"+session+"2", session, "user:login", "", start.Add(delta)),
		)
	}

	funnel := BuildFunnel(traces)
	if len(funnel.Edges) != 1 {
		t.Fatalf("unexpected edges: %+v", funnel.Edges)
	}
	edge := funnel.Edges[0]
	if edge.AverageDuration != 2*time.Second || edge.MedianDuration != 2*time.Second {
		t.Fatalf("unexpected durations: %+v", edge)
	}
}

// TestFunnels returns one graph per session, newest first.
func TestFunnels(t *testing.T) {
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	traces := []Trace{
		funnelTrace("t1", "session-a", "article:read", "", start),
		funnelTrace("t2", "session-a", "user:login", "", start.Add(time.Second)),
		funnelTrace("t3", "session-b", "article:read", "", start.Add(2*time.Second)),
		funnelTrace("t4", "session-b", "user:login", "", start.Add(3*time.Second)),
	}

	funnels := Funnels(traces)
	if len(funnels) != 2 {
		t.Fatalf("returned %d funnels", len(funnels))
	}
	if len(funnels[0].Edges) != 1 || len(funnels[1].Edges) != 1 {
		t.Fatalf("unexpected funnels: %+v", funnels)
	}
}
