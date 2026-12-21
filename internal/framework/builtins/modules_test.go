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

	want := append([]string{"app", "auth", "docs", "insights", "jobs", "mailer", "messages", "scheduler", "sprints", "tasks", "whatsapp", "workspaces"}, generatedPrivateModules...)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("built-in modules = %v, want %v", got, want)
	}
}

func TestTaskMenuContainsInsightsOverviewAndSprintChartHierarchy(t *testing.T) {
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
	var containsMenuKey func([]framework.MenuItem, string) bool
	containsMenuKey = func(items []framework.MenuItem, key string) bool {
		for _, item := range items {
			if item.Key == key || containsMenuKey(item.Children, key) {
				return true
			}
		}
		return false
	}
	if containsMenuKey(menu, "metrics") {
		t.Fatal("Metrics menu should not be registered")
	}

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
		"tasks-archive",
		"sprints",
		"insights",
	}
	if !reflect.DeepEqual(childKeys, want) {
		t.Fatalf("tasks submenu = %v, want %v", childKeys, want)
	}
	var insights *framework.MenuItem
	for index := range tasks.Children {
		if tasks.Children[index].Key == "insights" {
			insights = &tasks.Children[index]
			break
		}
	}
	if insights == nil {
		t.Fatal("insights menu is not nested below tasks")
	}
	if insights.Href != "/insights" || len(insights.Children) != 0 {
		t.Fatalf("insights menu = %#v, want a direct Insights page without an Overview submenu", insights)
	}

	var sprints *framework.MenuItem
	for index := range tasks.Children {
		if tasks.Children[index].Key == "sprints" {
			sprints = &tasks.Children[index]
			break
		}
	}
	if sprints == nil {
		t.Fatal("sprints menu is not nested below tasks")
	}
	wantSprintChildren := []string{"sprints-management", "plan", "burndown-burnup", "sprints-velocity", "sprints-completion"}
	sprintChildKeys := make([]string, len(sprints.Children))
	for index, child := range sprints.Children {
		sprintChildKeys[index] = child.Key
	}
	if !reflect.DeepEqual(sprintChildKeys, wantSprintChildren) {
		t.Fatalf("sprints submenu = %v, want %v", sprintChildKeys, wantSprintChildren)
	}
	for _, item := range menu {
		if item.Key == "sprints" || item.Key == "plan" || item.Key == "insights" {
			t.Fatalf("%s should not be a root menu item: %#v", item.Key, item)
		}
	}
}
