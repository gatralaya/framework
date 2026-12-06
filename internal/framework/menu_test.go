package framework

import "testing"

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

func TestMenuPreservesSubmenuEntries(t *testing.T) {
	before := len(registered)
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
	if parent.Key != "z_parent" || len(parent.Children) != 3 {
		t.Fatalf("menu parent/submenu = %+v; want three child entries", parent)
	}
	if parent.Children[0].Href != "/tasks?view=board" ||
		parent.Children[1].Href != "/tasks?view=list" ||
		parent.Children[2].Href != "/tasks?view=archive" {
		t.Fatalf("submenu URLs = %+v", parent.Children)
	}
}
