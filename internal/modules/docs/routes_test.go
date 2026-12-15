package docs

import (
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

func TestDocsRoutesRemainPublicAndOwnedByDocs(t *testing.T) {
	want := map[string]bool{
		"GET /docs":                   true,
		"GET /docs/{lang}/{slug}":     true,
		"GET /docs/{slug}":            true,
		"GET /api/docs/{lang}/search": true,
		"GET /api/docs/{lang}/{slug}": true,
		"GET /api/docs/{slug}":        true,
	}

	for _, route := range routes(NewHandler()) {
		key := route.Method + " " + route.Path
		if !want[key] {
			t.Errorf("unexpected docs route: %s", key)
			continue
		}
		if route.Access != framework.AccessPublic {
			t.Errorf("%s access = %v, want public", key, route.Access)
		}
		delete(want, key)
	}
	for key := range want {
		t.Errorf("missing docs-owned route: %s", key)
	}
}
