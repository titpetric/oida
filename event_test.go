package oida

import (
	"context"
	"testing"
)

// TestEvent records the step on the trace and its event span.
func TestEvent(t *testing.T) {
	tracer, _ := newTestTracer(t, nil)
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatalf("start trace: %v", err)
	}

	span := Event(ctx, " user:login ", "article:read")
	if span == nil || span.Kind != KindEvent || span.Name != "user:login" {
		t.Fatalf("unexpected span: %+v", span)
	}
	if !span.Ended() {
		t.Fatal("the event span stayed open")
	}
	if value, ok := span.Attributes[AttrFunnelStep]; !ok || value != "user:login" {
		t.Fatalf("unexpected span attributes: %+v", span.Attributes)
	}
	if value, ok := span.Attributes[AttrFunnelFrom]; !ok || value != "article:read" {
		t.Fatalf("unexpected span attributes: %+v", span.Attributes)
	}

	tracer.Finish(trace)
	if value, ok := trace.Attributes[AttrFunnelStep]; !ok || value != "user:login" {
		t.Fatalf("unexpected trace attributes: %+v", trace.Attributes)
	}
	if value, ok := trace.Attributes[AttrFunnelFrom]; !ok || value != "article:read" {
		t.Fatalf("unexpected trace attributes: %+v", trace.Attributes)
	}
}

// TestEventKeepsFirstStep leaves the trace's step and origin alone once set.
func TestEventKeepsFirstStep(t *testing.T) {
	tracer, _ := newTestTracer(t, nil)
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatalf("start trace: %v", err)
	}

	Event(ctx, "cart:view")
	Event(ctx, "cart:pay", "cart:items")
	tracer.Finish(trace)

	if value, ok := trace.Attributes[AttrFunnelStep]; !ok || value != "cart:view" {
		t.Fatalf("unexpected trace step: %+v", trace.Attributes)
	}
	if value, ok := trace.Attributes[AttrFunnelFrom]; ok {
		t.Fatalf("a later event wrote a predecessor onto the trace: %q", value)
	}
}

// TestFunnel records the graph types of the public API.
func TestFunnel(t *testing.T) {
	funnel := Funnel{
		Sessions: 1,
		Steps:    []FunnelNode{{Name: "article:read", Count: 1}},
		Edges:    []FunnelEdge{{From: "article:read", To: "user:login"}},
	}
	if funnel.Sessions != 1 || len(funnel.Steps) != 1 || len(funnel.Edges) != 1 {
		t.Fatalf("unexpected funnel: %+v", funnel)
	}
}

// TestFunnelNode records one step of the public API.
func TestFunnelNode(t *testing.T) {
	node := FunnelNode{Name: "article:read", Count: 1}
	if node.Name != "article:read" || node.Count != 1 {
		t.Fatalf("unexpected node: %+v", node)
	}
}

// TestFunnelEdge records one transition of the public API.
func TestFunnelEdge(t *testing.T) {
	edge := FunnelEdge{From: "article:read", To: "user:login"}
	if edge.From != "article:read" || edge.To != "user:login" {
		t.Fatalf("unexpected edge: %+v", edge)
	}
}

// TestEventNil records nothing without a trace or a name.
func TestEventNil(t *testing.T) {
	if span := Event(context.Background(), "article:read"); span != nil {
		t.Fatalf("an empty context recorded %+v", span)
	}

	tracer, _ := newTestTracer(t, nil)
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatalf("start trace: %v", err)
	}
	if span := Event(ctx, " "); span != nil {
		t.Fatalf("an empty name recorded %+v", span)
	}
	tracer.Finish(trace)
	if len(trace.Spans) != 1 {
		t.Fatalf("the trace recorded %d spans", len(trace.Spans))
	}
}
