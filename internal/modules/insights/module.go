// Package insights registers the workspace insights module.
package insights

import (
	"github.com/gatralaya/framework/internal/framework/core"
)

func init() {
	framework.RegisterModuleNamed("insights", Register)
}

// Register installs the standalone insights API routes.
func Register(a *framework.App) {
	handler := NewHandler(a.DB().DB, a.TenantDatabases()).WithBaseURL(a.Config().BaseURL)
	framework.RegisterMenu(framework.MenuItem{
		Key:       "insights",
		Href:      "/insights",
		LabelKey:  "app.menu.insights",
		DescKey:   "app.dashboard.insights_desc",
		ParentKey: "tasks",
		AfterKey:  "plan",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "insights-overview",
		Href:      "/insights",
		LabelKey:  "app.menu.overview",
		ParentKey: "insights",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "burndown-burnup",
		Href:      "/insights/sprints/burndown",
		LabelKey:  "app.menu.burndown-burnup",
		ParentKey: "insights",
		AfterKey:  "insights-overview",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "insights-velocity",
		Href:      "/insights/velocity",
		LabelKey:  "app.menu.velocity",
		ParentKey: "insights",
		AfterKey:  "burndown-burnup",
	})
	framework.RegisterMenu(framework.MenuItem{
		Key:       "insights-sprint-completion",
		Href:      "/insights/sprint-completion",
		LabelKey:  "app.menu.insights-sprint-completion",
		ParentKey: "insights",
		AfterKey:  "insights-velocity",
	})
	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})
}
