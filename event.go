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

// maxEventName matches the transaction name limit, so a funnel step cannot
// carry an unbounded value into the retained window or the graph.
const maxEventName = 256

// Event records a funnel step as a KindEvent span on the trace in ctx. Each
// call adds a step; a finished trace or a span over the trace limit records
// nothing and returns nil.
func Event(ctx context.Context, name string, from ...string) *Span {
	trace := TraceFromContext(ctx)
	if trace == nil {
		return nil
	}
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxEventName {
		return nil
	}

	ctx, span := trace.StartSpan(ctx, name, KindEvent)
	if span == nil {
		return nil
	}
	span.SetAttribute(AttrFunnelStep, name)
	if len(from) > 0 {
		if predecessor := strings.TrimSpace(from[0]); predecessor != "" && len(predecessor) <= maxEventName {
			span.SetAttribute(AttrFunnelFrom, predecessor)
		}
	}
	span.End()
	return span
}
