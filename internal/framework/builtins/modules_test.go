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

	want := append([]string{"app", "auth", "docs", "insights", "jobs", "mailer", "plan", "scheduler", "sprints", "tasks", "workspaces"}, generatedPrivateModules...)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("built-in modules = %v, want %v", got, want)
	}
}

func TestTaskMenuContainsSprintsPlanAndInsights(t *testing.T) {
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
	var tasks *framework.MenuItem
	for index := range menu {
		if menu[index].Key == "tasks" {
			tasks = &menu[index]
			break
		}
	}
	if tasks == nil {
		t.Fatalf("tasks menu not registered: %#v", menu)
	}
	childKeys := make([]string, len(tasks.Children))
	for index, child := range tasks.Children {
		childKeys[index] = child.Key
	}
	want := []string{
		"tasks-backlog",
		"tasks-board",
		"tasks-list",
		"tasks-archive",
		"sprints",
		"plan",
		"insights",
	}
	if !reflect.DeepEqual(childKeys, want) {
		t.Fatalf("tasks submenu = %v, want %v", childKeys, want)
	}
	for _, item := range menu {
		if item.Key == "sprints" || item.Key == "plan" || item.Key == "insights" {
			t.Fatalf("%s should be nested below tasks, got root item: %#v", item.Key, item)
		}
	}
}
