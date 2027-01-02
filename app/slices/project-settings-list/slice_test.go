package projectsettingslist_test

import (
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"testing"
	"time"

	"notify/app/events"
	"notify/app/kit/kittest"
	projectsettingslist "notify/app/slices/project-settings-list"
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

var badge = regexp.MustCompile(`data-colour="(\w+)">(\w+)</span>\s*<span class="name">([^<]+)<`)

// rows reads the list off the page as "shorthand name colour".
func rows(t *testing.T, history ...events.Event) []string {
	t.Helper()
	s := kittest.Start(t, projectsettingslist.Register)
	s.Given(history...)
	status, body := s.Get("/projects")
	if status != http.StatusOK {
		t.Fatalf("status %d: %s", status, body)
	}
	var got []string
	for _, m := range badge.FindAllStringSubmatch(body, -1) {
		got = append(got, m[2]+" "+m[3]+" "+m[1])
	}
	return got
}

func assertRows(t *testing.T, history []events.Event, want ...string) {
	t.Helper()
	if got := rows(t, history...); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEmptyBeforeAnyProjectIsCreated(t *testing.T) {
	assertRows(t, nil)
}

func TestShowsTheProjectsCreatedSoFar(t *testing.T) {
	assertRows(t, []events.Event{created(1, "Work", "Blue"), created(2, "Mum", "Green")},
		"1W Work Blue", "2M Mum Green")
}

func TestShowsAllSixProjects(t *testing.T) {
	history := []events.Event{
		created(1, "Work", "Blue"), created(2, "Mum", "Green"), created(3, "Friends", "Red"),
		created(4, "Health", "Purple"), created(5, "Travel", "Orange"), created(6, "Hobbies", "Teal"),
	}
	assertRows(t, history,
		"1W Work Blue", "2M Mum Green", "3F Friends Red", "4H Health Purple", "5T Travel Orange", "6H Hobbies Teal")
}

func TestDropsADeletedProject(t *testing.T) {
	assertRows(t, []events.Event{created(1, "Work", "Blue"), created(2, "Mum", "Green"), deleted("2M", "Mum")},
		"1W Work Blue")
}

func TestShowsARecycledCodeAgain(t *testing.T) {
	assertRows(t, []events.Event{created(2, "Mum", "Green"), deleted("2M", "Mum"), created(2, "Music", "Red")},
		"2M Music Red")
}

func TestOrdersProjectsByNumber(t *testing.T) {
	assertRows(t, []events.Event{created(2, "Mum", "Green"), created(1, "Work", "Blue")},
		"1W Work Blue", "2M Mum Green")
}
