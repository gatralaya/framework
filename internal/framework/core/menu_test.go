package framework

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestMenuVisibilityEndpointIsSerialized(t *testing.T) {
	item := MenuItem{
		Key:                "usage",
		VisibilityEndpoint: "/api/usage",
		ParentKey:          "tasks",
		AtEnd:              true,
	}
	encoded, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["visibilityEndpoint"] != "/api/usage" {
		t.Fatalf("visibility endpoint = %v, want /api/usage", decoded["visibilityEndpoint"])
	}
	if decoded["atEnd"] != true {
		t.Fatalf("atEnd = %v, want true", decoded["atEnd"])
	}
	if _, ok := decoded["parentKey"]; ok {
		t.Fatalf("ParentKey should not be serialized: %s", encoded)
	}
}

// TestMenuAutoFromModules memastikan menu /app tergenerate dari modul yang
// terdaftar (dashboard selalu pertama) tanpa daftar hardcode di halaman.
func TestMenuAutoFromModules(t *testing.T) {
	// Modul auth/tasks didaftarkan lewat import di test integrasi lain; di
	// package framework murni kita daftarkan dua entri contoh lalu bandingkan urutan.
	before := len(registered)
	RegisterMenu(MenuItem{Key: "z_test", Href: "/z", LabelKey: "app.menu.z"})
	t.Cleanup(func() {
		menuMu.Lock()
		registered = registered[:before]
		menuMu.Unlock()
	})

	menu := Menu()
	if len(menu) < 2 {
		t.Fatalf("menu terlalu pendek: %d", len(menu))
	}
	if menu[0].Key != "dashboard" || menu[0].Href != "/app" {
		t.Fatalf("entri pertama harus dashboard, dapat %+v", menu[0])
	}
	last := menu[len(menu)-1]
	if last.Key != "z_test" || last.Href != "/z" {
		t.Fatalf("entri terakhir harus z_test, dapat %+v", last)
	}
}

func TestMenuPlacesUsageAndAdminAtEndIndependentOfRegistrationOrder(t *testing.T) {
	before := len(registered)
	RegisterMenu(MenuItem{Key: "z_admin", Href: "/admin", AfterKey: "z_usage", AtEnd: true})
	RegisterMenu(MenuItem{Key: "z_other", Href: "/other"})
	RegisterMenu(MenuItem{Key: "z_usage", Href: "/usage", AtEnd: true})
	RegisterMenu(MenuItem{Key: "z_workspace", Href: "/workspaces"})
	RegisterMenu(MenuItem{Key: "z_late", Href: "/late"})
	t.Cleanup(func() {
		menuMu.Lock()
		registered = registered[:before]
		menuMu.Unlock()
	})

	menu := Menu()
	if len(menu) < 4 {
		t.Fatalf("menu too short: %d", len(menu))
	}
	keys := make([]string, len(menu))
	for index, item := range menu {
		keys[index] = item.Key
	}
	want := []string{"dashboard", "z_other", "z_workspace", "z_late", "z_usage", "z_admin"}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("menu order = %v, want %v", keys, want)
	}
}

func TestMenuAttachesModuleSubmenusToTheirParent(t *testing.T) {
	before := len(registered)
	RegisterMenu(MenuItem{
		Key:       "z_sprints",
		Href:      "/sprints",
		LabelKey:  "app.menu.sprints",
		ParentKey: "z_parent",
		AfterKey:  "z_archive",
	})
	RegisterMenu(MenuItem{
		Key:       "z_plan",
		Href:      "/sprints/plan",
		LabelKey:  "app.menu.plan",
		ParentKey: "z_parent",
		AfterKey:  "z_sprints",
	})
	RegisterMenu(MenuItem{
		Key:       "z_insights",
		Href:      "/insights",
		LabelKey:  "app.menu.insights",
		ParentKey: "z_parent",
		AfterKey:  "z_plan",
	})
	RegisterMenu(MenuItem{
		Key:      "z_parent",
		Href:     "/tasks?view=board",
		LabelKey: "app.menu.tasks",
		Children: []MenuItem{
			{Key: "z_board", Href: "/tasks?view=board", LabelKey: "tasks.view.board"},
			{Key: "z_list", Href: "/tasks?view=list", LabelKey: "tasks.view.list"},
			{Key: "z_archive", Href: "/tasks?view=archive", LabelKey: "tasks.view.archive"},
		},
	})
	t.Cleanup(func() {
		menuMu.Lock()
		registered = registered[:before]
		menuMu.Unlock()
	})

	menu := Menu()
	parent := menu[len(menu)-1]
	if parent.Key != "z_parent" || len(parent.Children) != 6 {
		t.Fatalf("menu parent/submenu = %+v; want six child entries", parent)
	}
	if parent.Children[0].Href != "/tasks?view=board" ||
		parent.Children[1].Href != "/tasks?view=list" ||
		parent.Children[2].Href != "/tasks?view=archive" ||
		parent.Children[3].Key != "z_sprints" ||
		parent.Children[4].Key != "z_plan" ||
		parent.Children[5].Key != "z_insights" {
		t.Fatalf("submenu URLs = %+v", parent.Children)
	}
}
