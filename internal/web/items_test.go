package web

import (
	"slices"
	"testing"
	"time"

	"github.com/dfalling/tareas/internal/todos"
)

func linkURLs(links []todoLink) []string {
	out := make([]string, len(links))
	for i, l := range links {
		out[i] = l.URL
	}
	return out
}

func TestItemsLinkRow(t *testing.T) {
	t.Parallel()

	a := &App{locale: "en", loc: time.UTC}
	notes := "guide at https://docs.example.com/intro, plus https://ref.example"
	got := a.items([]todos.Todo{
		{ID: 1, Title: "Read https://example.com/post"},
		{ID: 2, Title: "Docs", Notes: &notes},
		{ID: 3, Title: "No links"},
	}, time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC))

	if want := []string{"https://example.com/post"}; !slices.Equal(linkURLs(got[0].Links), want) {
		t.Errorf("title links = %v, want %v", linkURLs(got[0].Links), want)
	}
	if got[0].Links[0].Aria != "Open https://example.com/post in a new tab" {
		t.Errorf("aria label = %q, want the localized open-in-new-tab label", got[0].Links[0].Aria)
	}

	// The trailing comma is prose, not part of the address.
	if want := []string{"https://docs.example.com/intro", "https://ref.example"}; !slices.Equal(linkURLs(got[1].Links), want) {
		t.Errorf("notes links = %v, want %v", linkURLs(got[1].Links), want)
	}

	if got[2].Links != nil {
		t.Errorf("todo without links = %v, want none", got[2].Links)
	}
}

func TestCreateDueDefault(t *testing.T) {
	t.Parallel()

	a := &App{locale: "en", loc: time.UTC}
	today := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)

	for _, tc := range []struct {
		view todos.View
		want string
	}{
		{todos.ViewToday, "2026-12-14"},
		{todos.ViewUpcoming, "2026-12-15"},
		{todos.ViewUnscheduled, ""},
		{todos.ViewCompleted, ""},
	} {
		page := a.buildListPage(tc.view, todos.Tabs{}, today, "csrf")
		if page.Create.DueDate != tc.want {
			t.Errorf("%s tab default due date = %q, want %q", tc.view, page.Create.DueDate, tc.want)
		}
	}
}
