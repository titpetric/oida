package oida

import (
	"context"
	"strings"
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
	if _, ok := trace.Attributes[AttrFunnelStep]; ok {
		t.Fatalf("Event wrote a step onto the trace: %+v", trace.Attributes)
	}
}

// TestEventKeepsEveryStep records each call as its own event span, and
// BuildFunnel turns them into ordered steps.
func TestEventKeepsEveryStep(t *testing.T) {
	tracer, _ := newTestTracer(t, nil)
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatalf("start trace: %v", err)
	}

	Event(ctx, "cart:view")
	Event(ctx, "cart:pay", "cart:view")
	Event(ctx, "cart:done")
	tracer.Finish(trace)

	events := 0
	for _, span := range trace.Spans {
		if span != nil && span.Kind == KindEvent {
			events++
		}
	}
	if events != 3 {
		t.Fatalf("recorded %d event spans, want 3", events)
	}
	funnel := BuildFunnel(tracer.Traces())
	if len(funnel.Steps) != 3 || len(funnel.Edges) != 2 {
		t.Fatalf("unexpected funnel: %+v", funnel)
	}
	edges := map[string]bool{}
	for _, edge := range funnel.Edges {
		edges[edge.From+"->"+edge.To] = true
	}
	for _, want := range []string{"cart:view->cart:pay", "cart:pay->cart:done"} {
		if !edges[want] {
			t.Fatalf("missing transition %q in %+v", want, funnel.Edges)
		}
	}
}

// TestEventFinishedTrace records nothing after a trace has finished.
func TestEventFinishedTrace(t *testing.T) {
	tracer, _ := newTestTracer(t, nil)
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatalf("start trace: %v", err)
	}
	tracer.Finish(trace)
	spans := len(trace.Spans)
	if span := Event(ctx, "late:step"); span != nil {
		t.Fatalf("a finished trace recorded %+v", span)
	}
	if len(trace.Spans) != spans {
		t.Fatalf("a finished trace gained a span")
	}
	if _, ok := trace.Attributes[AttrFunnelStep]; ok {
		t.Fatalf("a finished trace gained an attribute: %+v", trace.Attributes)
	}
}

// TestEventRejectsOverlongStep records no step name past the transaction limit.
func TestEventRejectsOverlongStep(t *testing.T) {
	tracer, _ := newTestTracer(t, nil)
	ctx, trace, err := tracer.StartTrace(context.Background(), "request")
	if err != nil {
		t.Fatalf("start trace: %v", err)
	}
	if span := Event(ctx, strings.Repeat("x", maxEventName+1)); span != nil {
		t.Fatalf("an overlong step recorded %+v", span)
	}
	tracer.Finish(trace)
	if _, ok := trace.Attributes[AttrFunnelStep]; ok {
		t.Fatalf("an overlong step reached the trace")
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
