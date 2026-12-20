// Package sprints menyediakan pengelolaan sprint lintas task dalam workspace.
package sprints

import (
	"context"
	"strings"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("sprints", Register)
}

// Register memasang rute dan menu modul Sprint.
func Register(a *framework.App) {
	repo := NewRepository(a.DB().DB)
	handler := NewHandler(NewService(repo), a.TenantDatabases()).WithControlDB(a.DB().DB).WithBaseURL(a.Config().BaseURL)

	store := collectionstore.New(a.DB().DB)
	handler.lookupUser = func(email string) (string, bool) {
		result, err := store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{Field: "email_norm", Op: collectionstore.OpEqual, Value: strings.ToLower(strings.TrimSpace(email))}},
			Limit:   1,
		})
		if err != nil || len(result.Documents) == 0 {
			return "", false
		}
		return result.Documents[0].ID, true
	}
	handler.lookupEmail = func(userID string) (string, bool) {
		record, err := store.Get(context.Background(), collectionstore.UsersCollection, userID)
		if err != nil {
			return "", false
		}
		email, _ := record.Metadata["email"].(string)
		return email, email != ""
	}
	planHandler := NewPlanHandler(a.Config().BaseURL)
	planHandler.lookupUser = handler.lookupUser

	framework.RegisterMenu(framework.MenuItem{
		Key:       "sprints",
		Href:      "/sprints",
		LabelKey:  "app.menu.sprints",
		DescKey:   "app.dashboard.sprints_desc",
		ParentKey: "tasks",
		AfterKey:  "tasks-archive",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "sprints-management",
		Href:      "/sprints",
		LabelKey:  "app.menu.sprints-management",
		ParentKey: "sprints",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "plan",
		Href:      "/sprints/plan",
		LabelKey:  "app.menu.plan",
		DescKey:   "app.dashboard.plan_desc",
		ParentKey: "sprints",
		AfterKey:  "sprints-management",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "burndown-burnup",
		Href:      "/sprints/burndown",
		LabelKey:  "app.menu.burndown-burnup",
		ParentKey: "sprints",
		AfterKey:  "sprints-management",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "sprints-velocity",
		Href:      "/sprints/velocity",
		LabelKey:  "app.menu.velocity",
		ParentKey: "sprints",
		AfterKey:  "burndown-burnup",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "sprints-completion",
		Href:      "/sprints/completion",
		LabelKey:  "app.menu.insights-sprint-completion",
		ParentKey: "sprints",
		AfterKey:  "sprints-velocity",
	})

	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: append(routes(handler), planRoutes(planHandler)...),
	})
}
