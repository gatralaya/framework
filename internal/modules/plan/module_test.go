package plan

import (
	"testing"

	framework "github.com/gatralaya/framework/internal/framework/core"
)

func TestPlanRoute(t *testing.T) {
	h := &Handler{}
	got := routes(h)
	if len(got) != 1 || got[0].Method != "GET" ||
		got[0].Path != "/plan" || got[0].Access != framework.AccessPublic {
		t.Fatalf("plan routes = %#v", got)
	}
}
