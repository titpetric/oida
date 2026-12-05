package tests_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
