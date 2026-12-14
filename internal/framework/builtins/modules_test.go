package builtins

import (
	"reflect"
	"sort"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestBuiltInModulesRegister(t *testing.T) {
	statuses := framework.ModuleStatuses()
	got := make([]string, len(statuses))
	for i, status := range statuses {
		got[i] = status.Name
	}

	sort.Strings(got)

	want := append([]string{"auth", "docs", "index", "insights", "jobs", "mailer", "plan", "scheduler", "sprints", "tasks", "workspaces"}, generatedPrivateModules...)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("built-in modules = %v, want %v", got, want)
	}
}

func TestPlanMenuFollowsSprints(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port:        "0",
		DatabaseURL: ":memory:",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })
	app.MountModules()

	menu := framework.Menu()
	sprintsIndex := -1
	planIndex := -1
	insightsIndex := -1
	for index, item := range menu {
		switch item.Key {
		case "sprints":
			sprintsIndex = index
		case "plan":
			planIndex = index
		case "insights":
			insightsIndex = index
		}
	}
	if sprintsIndex == -1 || planIndex == -1 {
		t.Fatalf("menu items not registered: %#v", menu)
	}
	if planIndex != sprintsIndex+1 {
		t.Fatalf("plan menu index = %d, sprints index = %d; plan must be directly below sprints", planIndex, sprintsIndex)
	}
	if insightsIndex != planIndex+1 {
		t.Fatalf("insights menu index = %d, plan index = %d; insights must be directly below plan", insightsIndex, planIndex)
	}
}
