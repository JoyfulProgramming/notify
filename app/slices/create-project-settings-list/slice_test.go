package createprojectsettingslist_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"notify/app/events"
	"notify/app/kit/kittest"
	createprojectsettingslist "notify/app/slices/create-project-settings-list"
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

type row struct{ shorthand, name, colour string }

func rows(s *kittest.Slice) []row {
	var got []row
	for _, project := range s.Page("/projects").TestID("project-list").AllTestID("project") {
		shorthand := project.TestID("project-shorthand")
		got = append(got, row{shorthand.Text(), project.TestID("project-name").Text(), shorthand.Attr("data-colour")})
	}
	return got
}

func assertRows(t *testing.T, got []row, want ...row) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEmptyBeforeAnyProjectIsCreated(t *testing.T) {
	s := kittest.Start(t, createprojectsettingslist.Register)

	page := s.Page("/projects")

	page.TestID("no-projects")
	assertRows(t, rows(s))
}

func TestShowsTheProjectsCreatedSoFar(t *testing.T) {
	s := kittest.Start(t, createprojectsettingslist.Register)
	s.Given(
		created(1, "Work", "Blue"),
		created(2, "Mum", "Green"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1W", "Work", "Blue"},
		row{"2M", "Mum", "Green"},
	)
}

func TestShowsAllSixProjects(t *testing.T) {
	s := kittest.Start(t, createprojectsettingslist.Register)
	s.Given(
		created(1, "Work", "Blue"),
		created(2, "Mum", "Green"),
		created(3, "Friends", "Red"),
		created(4, "Health", "Purple"),
		created(5, "Travel", "Orange"),
		created(6, "Hobbies", "Teal"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1W", "Work", "Blue"},
		row{"2M", "Mum", "Green"},
		row{"3F", "Friends", "Red"},
		row{"4H", "Health", "Purple"},
		row{"5T", "Travel", "Orange"},
		row{"6H", "Hobbies", "Teal"},
	)
}

func TestDropsADeletedProject(t *testing.T) {
	s := kittest.Start(t, createprojectsettingslist.Register)
	s.Given(
		created(1, "Work", "Blue"),
		created(2, "Mum", "Green"),
		deleted("2M", "Mum"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1W", "Work", "Blue"},
	)
}

func TestShowsARecycledCodeAgain(t *testing.T) {
	s := kittest.Start(t, createprojectsettingslist.Register)
	s.Given(
		created(2, "Mum", "Green"),
		deleted("2M", "Mum"),
		created(2, "Music", "Red"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"2M", "Music", "Red"},
	)
}

func TestOrdersProjectsByNumber(t *testing.T) {
	s := kittest.Start(t, createprojectsettingslist.Register)
	s.Given(
		created(2, "Mum", "Green"),
		created(1, "Work", "Blue"),
	)

	got := rows(s)

	assertRows(t, got,
		row{"1W", "Work", "Blue"},
		row{"2M", "Mum", "Green"},
	)
}
