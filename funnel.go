package oida

import (
	"github.com/titpetric/oida/model"
)

// BuildFunnel returns the aggregate funnel DAG of the traces.
func BuildFunnel(traces []Trace) Funnel {
	return model.BuildFunnel(traces)
}

// Funnels returns one Funnel per session, newest first.
func Funnels(traces []Trace) []Funnel {
	return model.Funnels(traces)
}
