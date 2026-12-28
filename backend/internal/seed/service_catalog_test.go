package seed

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/vitomonte/experts-tourister/internal/domain"
)

func TestServiceCategoryGroups_matchMigration(t *testing.T) {
	raw, err := os.ReadFile("../../migrations/000115_service_category_groups.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(raw)

	var want, got []string
	for _, m := range regexp.MustCompile(`\('([^']+)', '([^']+)', '([^']+)', (\d+)\)`).FindAllStringSubmatch(sql, -1) {
		want = append(want, strings.Join(m[1:], "|"))
	}
	for i, g := range serviceCategoryGroups {
		if g.order != i+1 {
			t.Errorf("group %s: order %d, want %d", g.slug, g.order, i+1)
		}
		got = append(got, fmt.Sprintf("%s|%s|%s|%d", g.slug, g.name, g.iconKey, g.order))
	}
	if len(got) != 14 || !slices.Equal(got, want) {
		t.Errorf("groups differ from the migration:\n got %v\nwant %v", got, want)
	}

	want, got = nil, nil
	for _, m := range regexp.MustCompile(`\('([^']+)', '([^']+)'\)`).FindAllStringSubmatch(sql, -1) {
		want = append(want, m[1]+"|"+m[2])
	}
	for _, c := range serviceCatalog {
		got = append(got, c.slug+"|"+c.group)
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(got) != 28 || !slices.Equal(got, want) {
		t.Errorf("category mapping differs from the migration:\n got %v\nwant %v", got, want)
	}
}

func TestServiceSlugs_doNotCollide(t *testing.T) {
	owner := map[string]string{}
	claim := func(slug, who string) {
		if prev, ok := owner[slug]; ok {
			t.Errorf("slug %q is used by %s and %s", slug, prev, who)
		}
		owner[slug] = who
	}
	for _, slug := range domain.ReservedServiceSlugs {
		claim(slug, "route")
	}
	if owner["katalog"] == "" {
		t.Error("katalog must be reserved")
	}
	for _, g := range serviceCategoryGroups {
		claim(g.slug, "group")
	}
	for _, c := range serviceCatalog {
		if c.slug == "legal" {
			continue // документи живуть на /legal/<документ>, категорія — на /legal
		}
		claim(c.slug, "category")
	}
}

func TestReservedServiceSlugs_coverRoutes(t *testing.T) {
	raw, err := os.ReadFile("../../../packages/discover/src/routes.tsx")
	if err != nil {
		t.Skipf("frontend sources unavailable: %v", err)
	}
	routes := regexp.MustCompile(`<Route path="/?([a-z][a-z-]*)`).FindAllStringSubmatch(string(raw), -1)
	if len(routes) == 0 {
		t.Fatal("no routes found")
	}
	for _, m := range routes {
		if !slices.Contains(domain.ReservedServiceSlugs, m[1]) {
			t.Errorf("route %q is not reserved", m[1])
		}
	}
}
