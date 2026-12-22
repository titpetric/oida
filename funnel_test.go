package oida

import (
	"testing"

	"github.com/titpetric/oida/model"
)

// TestBuildFunnel aggregates the steps on the traces.
func TestBuildFunnel(t *testing.T) {
	traces := []Trace{
		{
			ID:        "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			SessionID: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			Attributes: Attributes{
				model.AttrFunnelStep: "article:read",
			},
		},
	}
	funnel := BuildFunnel(traces)
	if len(funnel.Steps) != 1 || funnel.Steps[0].Name != "article:read" {
		t.Fatalf("unexpected funnel: %+v", funnel)
	}
}

// TestFunnels returns the graph of each session.
func TestFunnels(t *testing.T) {
	traces := []Trace{
		{
			ID:        "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			SessionID: "01ARZ3NDEKTSV4RRFFQ69G5FAV",
			Attributes: Attributes{
				model.AttrFunnelStep: "article:read",
			},
		},
	}
	if got := len(Funnels(traces)); got != 1 {
		t.Fatalf("Funnels returned %d graphs", got)
	}
}
