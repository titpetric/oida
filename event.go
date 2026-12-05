package oida

import (
	"context"
	"strings"

	"github.com/titpetric/oida/model"
)

// Funnel is the aggregate graph of the steps a window of traces recorded.
type Funnel = model.Funnel

// FunnelNode records one step of the funnel.
type FunnelNode = model.FunnelNode

// FunnelEdge records an ordered transition between two steps.
type FunnelEdge = model.FunnelEdge

// KindEvent classifies a span that records a funnel step.
const KindEvent = model.KindEvent

// Attribute keys reserved for funnel steps.
const (
	// AttrFunnelStep names the funnel step a trace records.
	AttrFunnelStep = model.AttrFunnelStep

	// AttrFunnelFrom names the explicit predecessor of a funnel step.
	AttrFunnelFrom = model.AttrFunnelFrom
)

// Event records a funnel step on the trace in ctx.
func Event(ctx context.Context, name string, from ...string) *Span {
	trace := TraceFromContext(ctx)
	if trace == nil {
		return nil
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}

	ctx, span := trace.StartSpan(ctx, name, KindEvent)
	span.SetAttribute(AttrFunnelStep, name)
	predecessor := ""
	if len(from) > 0 {
		predecessor = strings.TrimSpace(from[0])
		if predecessor != "" {
			span.SetAttribute(AttrFunnelFrom, predecessor)
		}
	}
	// Mirror the step and its predecessor onto the trace only the first time:
	// a later step in the same trace must not restate the first one's origin.
	if _, ok := trace.Attribute(AttrFunnelStep); !ok {
		trace.SetAttribute(AttrFunnelStep, name)
		if predecessor != "" {
			trace.SetAttribute(AttrFunnelFrom, predecessor)
		}
	}
	span.End()
	return span
}
