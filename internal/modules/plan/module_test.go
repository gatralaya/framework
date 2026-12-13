package plan

import (
	"testing"

	framework "github.com/gatralaya/framework/internal/framework/core"
)

func TestPlanRouteAndMenu(t *testing.T) {
	h := &Handler{}
	got := routes(h)
	if len(got) != 1 || got[0].Method != "GET" ||
		got[0].Path != "/plan" || got[0].Access != framework.AccessPublic {
		t.Fatalf("plan routes = %#v", got)
	}

	app, err := framework.New(framework.Config{
		Port:        "0",
		DatabaseURL: ":memory:",
	})
	if err != nil {
		t.Fatal(err)
	}
	Register(app)
	found := false
	for _, item := range framework.Menu() {
		if item.Key == "plan" && item.Href == "/plan" &&
			item.LabelKey == "app.menu.plan" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("plan menu not registered: %#v", framework.Menu())
	}
}
