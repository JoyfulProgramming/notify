package createprojectscreen_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"notify/app/events"
	"notify/app/kit/kittest"
	createprojectscreen "notify/app/slices/create-project-screen"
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

func sixProjects() []events.Event {
	return []events.Event{
		created(1, "Work", "Blue"), created(2, "Mum", "Green"), created(3, "Friends", "Red"),
		created(4, "Health", "Purple"), created(5, "Travel", "Orange"), created(6, "Hobbies", "Teal"),
	}
}

func page(s *kittest.Slice) kittest.Element {
	return s.Page("/projects/new").TestID("create-project")
}

func colourStates(form kittest.Element) []string {
	var states []string
	for _, c := range form.AllTestID("colour") {
		states = append(states, c.Attr("title")+" "+c.Attr("data-state"))
	}
	return states
}

func TestShowsHowManyProjectSlotsAreUsed(t *testing.T) {
	s := kittest.Start(t, createprojectscreen.Register)
	s.Given(created(1, "Work", "Blue"), created(2, "Mum", "Green"))

	got := page(s).TestID("slots-used").Text()

	if want := "2 of 6 projects used"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSelectsTheFirstColourNotInUse(t *testing.T) {
	s := kittest.Start(t, createprojectscreen.Register)
	s.Given(created(1, "Work", "Blue"), created(2, "Mum", "Green"))

	got := colourStates(page(s))

	want := []string{"Blue used", "Green used", "Red selected", "Purple free", "Orange free", "Teal free"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPreviewsTheNextShortCodeNumber(t *testing.T) {
	s := kittest.Start(t, createprojectscreen.Register)
	s.Given(created(1, "Work", "Blue"), created(2, "Mum", "Green"))

	got := page(s).TestID("preview-shorthand").Text()

	if got != "3" {
		t.Errorf("got %q, want 3", got)
	}
}

func TestReusesTheNumberAndColourOfADeletedProject(t *testing.T) {
	s := kittest.Start(t, createprojectscreen.Register)
	s.Given(created(1, "Work", "Blue"), created(2, "Mum", "Green"), deleted("1W", "Work"))

	preview := page(s).TestID("preview-shorthand")

	if got := preview.Text() + " " + preview.Attr("data-colour"); got != "1 Blue" {
		t.Errorf("got %q, want %q", got, "1 Blue")
	}
}

func TestOffersTheSchedulesWithWhenTheyAreActive(t *testing.T) {
	s := kittest.Start(t, createprojectscreen.Register)

	var got []string
	for _, schedule := range page(s).AllTestID("schedule") {
		got = append(got, schedule.Text())
	}

	want := []string{
		"Evenings daily, 6pm - 9pm",
		"Weekends Sat - Sun, all day",
		"Business Hours Mon - Fri, 9am - 5pm",
		"Lunch daily, 12:30pm - 1:20pm",
		"Waking Hours daily, 7am - 11pm",
		"Any Time",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBlocksCreatingWhenAllSlotsAreUsed(t *testing.T) {
	s := kittest.Start(t, createprojectscreen.Register)
	s.Given(sixProjects()...)

	form := page(s)

	form.TestID("no-slots")
	if !form.TestID("create").HasAttr("disabled") {
		t.Error("Create Project is not disabled")
	}
}
