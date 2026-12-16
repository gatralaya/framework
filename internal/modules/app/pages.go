package app

import (
	"embed"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
)

//go:embed view/pages/skeleton.gohtml
var skeletonFS embed.FS

// appSkeleton adalah placeholder SSR /app yang geometrinya sama dengan UI
// hasil hidrasi React. Disimpan sebagai file terpisah agar mudah di-maintain.
// Penanda nav dan dashboard diganti sesuai menu yang terdaftar.
var appSkeleton = mustReadSkeleton()

func mustReadSkeleton() string {
	b, err := skeletonFS.ReadFile("view/pages/skeleton.gohtml")
	if err != nil {
		panic("app: baca skeleton: " + err.Error())
	}
	return string(b)
}

// navSkeleton mengganti penanda <!--NAV-SKELETON--> dengan item skeleton
// sebanyak menu terdaftar agar geometri SSR sama dengan UI hasil hidrasi.
func navSkeleton(skeleton string) string {
	item := `<div class="h-9 w-32 shrink-0 animate-pulse rounded-none bg-slate-200 md:w-full dark:bg-slate-800"></div>` +
		"\n        "
	var b strings.Builder
	for range len(framework.Menu()) {
		b.WriteString(item)
	}
	return strings.ReplaceAll(skeleton, "<!--NAV-SKELETON-->", b.String())
}

func dashboardSkeleton(skeleton string, menu []framework.MenuItem) string {
	var cards strings.Builder
	features := 0
	for _, item := range menu {
		if item.Key == "dashboard" || item.VisibilityEndpoint != "" {
			continue
		}
		writeDashboardSkeletonCard(&cards, item.DescKey != "")
		features++
		if item.Key == "tasks" {
			writeDashboardSkeletonCard(&cards, true)
			features++
		}
	}

	content := ""
	if features > 0 {
		content = `<div class="grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3">` +
			cards.String() +
			`</div>`
	}
	return strings.ReplaceAll(skeleton, "<!--DASHBOARD-SKELETON-->", content)
}

func writeDashboardSkeletonCard(b *strings.Builder, withDescription bool) {
	b.WriteString(`<div data-dashboard-skeleton-card class="card flex min-h-36 flex-col justify-between rounded-none p-3 text-sm sm:min-h-40 sm:p-6 sm:text-base md:p-8">`)
	b.WriteString(
		`<div class="flex min-w-0 items-start justify-between gap-2 sm:gap-4">` +
			`<div aria-hidden="true" class="h-4 w-3/5 animate-pulse bg-slate-200 dark:bg-slate-800"></div>` +
			`<div aria-hidden="true" class="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 sm:h-9 sm:w-9 dark:border-slate-700 dark:bg-slate-900">` +
			`<div class="h-4 w-4 animate-pulse bg-slate-200 dark:bg-slate-800"></div></div></div>`,
	)
	if withDescription {
		b.WriteString(
			`<div aria-hidden="true" class="mt-4 space-y-2">` +
				`<div class="h-3 w-full animate-pulse bg-slate-200 dark:bg-slate-800"></div>` +
				`<div class="h-3 w-4/5 animate-pulse bg-slate-200 dark:bg-slate-800"></div></div>`,
		)
	}
	b.WriteString(`</div>`)
}
