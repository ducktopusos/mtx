package sidebar

import (
	"slices"
	"strings"
	"testing"
)

func sectionDefaultsItems() []RoomItem {
	return []RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "D1", Name: "bob", Type: "dm"},
		{ID: "A1", Name: "github", Type: "app"},
		{ID: "C2", Name: "ops", Type: "room", Section: "Alerts", SectionOrder: 2},
		{ID: "C3", Name: "deploys", Type: "room", Section: "Engineering", SectionOrder: 1},
	}
}

func TestOrderedSectionsPlacesConfiguredBuiltins(t *testing.T) {
	items := sectionDefaultsItems()
	filtered := []int{0, 1, 2, 3, 4}

	got := orderedSectionsLegacy(items, filtered, map[string]SectionDefault{
		"Rooms":       {Order: new(-1)},
		"Engineering": {Order: new(1)},
		"Alerts":      {Order: new(2)},
		"Apps":        {Order: new(3)},
	})

	want := []string{"Rooms", "Engineering", "Alerts", "Apps", "People"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderedSectionsBuiltinWithoutOrderStaysLast(t *testing.T) {
	expanded := false
	items := sectionDefaultsItems()

	got := orderedSectionsLegacy(items, []int{0, 1, 2, 3, 4}, map[string]SectionDefault{
		"Rooms": {Collapsed: &expanded},
	})

	want := []string{"Engineering", "Alerts", "People", "Apps", "Rooms"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderedSectionsMergesBuiltinWithSameNamedCustom(t *testing.T) {
	items := []RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "pinned", Type: "room", Section: "Rooms", SectionOrder: 3},
		{ID: "C3", Name: "deploys", Type: "room", Section: "Engineering", SectionOrder: 1},
	}

	got := orderedSectionsLegacy(items, []int{0, 1, 2}, map[string]SectionDefault{
		"Rooms":       {Order: new(3)},
		"Engineering": {Order: new(1)},
	})

	want := []string{"Engineering", "Rooms"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSectionDefaultsReorderView(t *testing.T) {
	m := New(sectionDefaultsItems())
	m.SetSectionDefaults(map[string]SectionDefault{"Rooms": {Order: new(-1)}})

	view := m.View(30, 40)
	rooms := strings.Index(view, "Rooms")
	engineering := strings.Index(view, "Engineering")
	if rooms < 0 || engineering < 0 || rooms > engineering {
		t.Fatalf("Rooms should be drawn above Engineering:\n%s", view)
	}
}

func TestSectionDefaultsCollapsed(t *testing.T) {
	expanded, collapsed := false, true
	m := New(sectionDefaultsItems())

	if !m.IsCollapsed("Rooms") || !m.IsCollapsed("Apps") || m.IsCollapsed("Engineering") {
		t.Fatal("without defaults, Rooms and Apps start collapsed and custom sections expanded")
	}

	m.SetSectionDefaults(map[string]SectionDefault{
		"Rooms":       {Collapsed: &expanded},
		"Engineering": {Collapsed: &collapsed},
	})
	if m.IsCollapsed("Rooms") {
		t.Error("collapsed = false should expand Rooms")
	}
	if !m.IsCollapsed("Engineering") {
		t.Error("collapsed = true should collapse Engineering")
	}
	if !m.IsCollapsed("Apps") {
		t.Error("an entry-less Apps keeps its built-in default")
	}
	if view := m.View(30, 40); !strings.Contains(view, "general") || strings.Contains(view, "deploys") {
		t.Errorf("Rooms rows should show and Engineering rows hide:\n%s", view)
	}

	m.ToggleCollapse("Rooms")
	if !m.IsCollapsed("Rooms") {
		t.Error("a toggle wins over the configured default")
	}
}

func TestSectionDefaultsCollapsedOverridesStartCollapsed(t *testing.T) {
	expanded := false
	m := New(sectionDefaultsItems())
	m.SetStartCollapsed(true)
	m.SetSectionDefaults(map[string]SectionDefault{"People": {Collapsed: &expanded}})

	if m.IsCollapsed("People") {
		t.Error("collapsed = false should win over start_collapsed")
	}
	if !m.IsCollapsed("Alerts") {
		t.Error("an entry-less section follows start_collapsed")
	}
}
