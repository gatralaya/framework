package index

import (
	"embed"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
)

//go:embed view/pages/skeleton.gohtml
var skeletonFS embed.FS

// appSkeleton adalah placeholder SSR /app yang geometrinya sama dengan UI
// hasil hidrasi React. Disimpan sebagai file terpisah agar mudah di-maintain.
// Penanda <!--NAV-SKELETON--> diganti item sejumlah Menu() oleh navSkeleton().
var appSkeleton = mustReadSkeleton()

func mustReadSkeleton() string {
	b, err := skeletonFS.ReadFile("view/pages/skeleton.gohtml")
	if err != nil {
		panic("index: baca skeleton: " + err.Error())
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
