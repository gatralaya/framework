package sprints

import (
	"testing"

	framework "github.com/gatralaya/framework/internal/framework/core"
)

func TestPlanRoute(t *testing.T) {
	h := &PlanHandler{}
	got := planRoutes(h)
	if len(got) != 2 || got[0].Method != "GET" ||
		got[0].Path != "/sprints/plan" || got[0].Access != framework.AccessPublic {
		t.Fatalf("plan routes = %#v", got)
	}
	if got[1].Path != "/plan" || got[1].Handler == nil || got[1].Access != framework.AccessPublic {
		t.Fatalf("legacy Plan route = %#v", got[1])
	}
}
