package createprojectcolourpalette_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"notify/app/events"
	"notify/app/kit/kittest"
	createprojectcolourpalette "notify/app/slices/create-project-colour-palette"
)

var at = time.Date(2026, 8, 30, 9, 0, 0, 0, time.UTC)

func created(number int, name, colour string) events.ProjectCreated {
	code := strconv.Itoa(number) + name[:1]
	return events.ProjectCreated{
		ProjectID: code, Number: number, Shorthand: code, Name: name,
		Colour: colour, ScheduleID: "evenings", CreatedAt: at,
	}
}

func deleted(code, name string) events.ProjectDeleted {
	return events.ProjectDeleted{ProjectID: code, Shorthand: code, Name: name, DeletedAt: at}
}

type row struct{ order, name, hex, status string }

func rows(s *kittest.Slice) []row {
	var got []row
	for _, colour := range s.Page("/project-colours").TestID("colour-palette").AllTestID("colour") {
		got = append(got, row{
			colour.TestID("colour-order").Text(), colour.TestID("colour-name").Text(),
			colour.TestID("colour-hex").Text(), colour.TestID("colour-status").Text(),
		})
	}
	return got
}

func assertRows(t *testing.T, got []row, want ...row) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestShowsAllSixColoursInOrder(t *testing.T) {
	s := kittest.Start(t, createprojectcolourpalette.Register)

	got := rows(s)

	assertRows(t, got,
		row{"1", "Blue", "#3b82f6", "Free"},
		row{"2", "Green", "#10b981", "Free"},
		row{"3", "Red", "#ef4444", "Free"},
		row{"4", "Purple", "#8b5cf6", "Free"},
		row{"5", "Orange", "#f97316", "Free"},
		row{"6", "Teal", "#06b6d4", "Free"},
	)
}

func TestMarksColoursUsedByProjects(t *testing.T) {
	s := kittest.Start(t, createprojectcolourpalette.Register)
	s.Given(
		created(1, "Work", "Blue"),
		created(2, "Mum", "Green"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1", "Blue", "#3b82f6", "Used"},
		row{"2", "Green", "#10b981", "Used"},
		row{"3", "Red", "#ef4444", "Free"},
		row{"4", "Purple", "#8b5cf6", "Free"},
		row{"5", "Orange", "#f97316", "Free"},
		row{"6", "Teal", "#06b6d4", "Free"},
	)
}

func TestFreesTheColourOfADeletedProject(t *testing.T) {
	s := kittest.Start(t, createprojectcolourpalette.Register)
	s.Given(
		created(2, "Mum", "Green"),
		deleted("2M", "Mum"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1", "Blue", "#3b82f6", "Free"},
		row{"2", "Green", "#10b981", "Free"},
		row{"3", "Red", "#ef4444", "Free"},
		row{"4", "Purple", "#8b5cf6", "Free"},
		row{"5", "Orange", "#f97316", "Free"},
		row{"6", "Teal", "#06b6d4", "Free"},
	)
}

func TestKeepsASharedColourUsedUntilItsLastProjectIsDeleted(t *testing.T) {
	s := kittest.Start(t, createprojectcolourpalette.Register)
	s.Given(
		created(1, "Work", "Blue"),
		created(2, "Mum", "Blue"),
		deleted("2M", "Mum"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1", "Blue", "#3b82f6", "Used"},
		row{"2", "Green", "#10b981", "Free"},
		row{"3", "Red", "#ef4444", "Free"},
		row{"4", "Purple", "#8b5cf6", "Free"},
		row{"5", "Orange", "#f97316", "Free"},
		row{"6", "Teal", "#06b6d4", "Free"},
	)
}
