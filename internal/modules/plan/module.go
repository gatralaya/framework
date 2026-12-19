// Package plan — halaman perencanaan gantt lintas sprint.
package plan

import (
	"context"
	"strings"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("plan", Register)
}

// Register memasang rute dan menu modul Plan.
func Register(a *framework.App) {
	handler := NewHandler(a.Config().BaseURL)

	store := collectionstore.New(a.DB().DB)
	handler.lookupUser = func(email string) (string, bool) {
		result, err := store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{
				Field: "email_norm",
				Op:    collectionstore.OpEqual,
				Value: strings.ToLower(strings.TrimSpace(email)),
			}},
			Limit: 1,
		})
		if err != nil || len(result.Documents) == 0 {
			return "", false
		}
		return result.Documents[0].ID, true
	}

	framework.RegisterMenu(framework.MenuItem{
		Key:       "plan",
		Href:      "/plan",
		LabelKey:  "app.menu.plan",
		DescKey:   "app.dashboard.plan_desc",
		ParentKey: "sprints",
		AfterKey:  "sprints-management",
	})

	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})
}
