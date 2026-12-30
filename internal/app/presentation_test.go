//go:build !cms

package app

import (
	"context"
	"testing"
)

func TestCRMDealsShowBadgesAndFilters(t *testing.T) {
	devEnv(t)
	rt, err := Open(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Close()
	for _, dataset := range []string{"sales", "sales_eu"} {
		res, err := rt.Panel.Resource(context.Background(), dataset, "deals")
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"pipeline", "stage"} {
			f, ok := res.Field(name)
			if !ok || f.Column != "badge" || !f.Filterable || !f.Readonly {
				t.Errorf("%s deals.%s = %+v", dataset, name, f)
			}
		}
		status, _ := res.Field("status")
		pipeline, _ := res.Field("pipeline")
		stage, _ := res.Field("stage")
		if pipeline.FilterOrder == nil || stage.FilterOrder == nil || status.FilterOrder == nil ||
			!(*pipeline.FilterOrder < *stage.FilterOrder && *stage.FilterOrder < *status.FilterOrder) {
			t.Errorf("%s unexpected filter order", dataset)
		}
	}
}
