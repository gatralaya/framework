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

	want := []string{"auth", "docs", "index", "jobs", "mailer", "scheduler", "sprints", "tasks", "workspaces"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("built-in modules = %v, want %v", got, want)
	}
}
