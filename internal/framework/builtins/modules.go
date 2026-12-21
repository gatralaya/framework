// Package builtins imports the modules included in the Gatra server binary.
package builtins

// Keep public modules explicit: every imported package registers itself during init.
import _ "github.com/gatralaya/framework/internal/modules/app"

import (
	_ "github.com/gatralaya/framework/internal/modules/auth"
	_ "github.com/gatralaya/framework/internal/modules/docs"
	_ "github.com/gatralaya/framework/internal/modules/insights"
	_ "github.com/gatralaya/framework/internal/modules/jobs"
	_ "github.com/gatralaya/framework/internal/modules/mailer"
	_ "github.com/gatralaya/framework/internal/modules/messages"
	_ "github.com/gatralaya/framework/internal/modules/scheduler"
	_ "github.com/gatralaya/framework/internal/modules/sprints"
	_ "github.com/gatralaya/framework/internal/modules/tasks"
	_ "github.com/gatralaya/framework/internal/modules/whatsapp"
	_ "github.com/gatralaya/framework/internal/modules/workspaces"
)

var generatedPrivateModules []string
