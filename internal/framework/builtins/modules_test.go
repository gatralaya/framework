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
		"plan",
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
	if len(insights.Children) != 4 {
		t.Fatalf("insights submenu has %d items, want Overview, chart, velocity, and sprint completion: %#v", len(insights.Children), insights.Children)
	}
	overview, chart, velocity, completion := insights.Children[0], insights.Children[1], insights.Children[2], insights.Children[3]
	if overview.Key != "insights-overview" ||
		overview.Href != "/insights" ||
		overview.LabelKey != "app.menu.overview" {
		t.Fatalf("insights overview menu = %#v, want Overview at existing route", overview)
	}
	if chart.Key != "burndown-burnup" ||
		chart.Href != "/insights/sprints/burndown" ||
		chart.LabelKey != "app.menu.burndown-burnup" {
		t.Fatalf("insights chart menu = %#v, want one Burnup & Burndown child at canonical route", chart)
	}
	if velocity.Key != "insights-velocity" ||
		velocity.Href != "/insights/velocity" ||
		velocity.LabelKey != "app.menu.velocity" {
		t.Fatalf("insights velocity menu = %#v, want Velocity child after the chart", velocity)
	}
	if completion.Key != "insights-sprint-completion" ||
		completion.Href != "/insights/sprint-completion" ||
		completion.LabelKey != "app.menu.insights-sprint-completion" {
		t.Fatalf("insights sprint completion menu = %#v, want Sprint Completion child after Velocity", completion)
	}
	for _, item := range menu {
		if item.Key == "sprints" || item.Key == "plan" || item.Key == "insights" {
			t.Fatalf("%s should be nested below tasks, got root item: %#v", item.Key, item)
		}
	}
}
