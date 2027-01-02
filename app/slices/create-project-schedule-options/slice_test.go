package createprojectscheduleoptions_test

import (
	"slices"
	"testing"

	"notify/app/kit/kittest"
	createprojectscheduleoptions "notify/app/slices/create-project-schedule-options"
)

type row struct{ id, name, status string }

func rows(s *kittest.Slice) []row {
	var got []row
	for _, schedule := range s.Page("/schedules").TestID("schedule-options").AllTestID("schedule") {
		got = append(got, row{
			schedule.TestID("schedule-id").Text(), schedule.TestID("schedule-name").Text(),
			schedule.TestID("schedule-status").Text(),
		})
	}
	return got
}

func TestShowsAllSixSchedulesInOrder(t *testing.T) {
	s := kittest.Start(t, createprojectscheduleoptions.Register)

	got := rows(s)

	want := []row{
		{"any-time", "Any Time", "Always active"},
		{"waking-hours", "Waking Hours", "Set times"},
		{"lunch", "Lunch", "Set times"},
		{"business-hours", "Business Hours", "Set times"},
		{"evenings", "Evenings", "Set times"},
		{"weekends", "Weekends", "Set times"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestLinksEachScheduleToItsTimes(t *testing.T) {
	s := kittest.Start(t, createprojectscheduleoptions.Register)

	page := s.Page("/schedules")

	var got []string
	for _, name := range page.TestID("schedule-options").AllTestID("schedule-name") {
		got = append(got, name.Attr("href"))
	}
	want := []string{
		"/schedules/any-time/time-slots",
		"/schedules/waking-hours/time-slots",
		"/schedules/lunch/time-slots",
		"/schedules/business-hours/time-slots",
		"/schedules/evenings/time-slots",
		"/schedules/weekends/time-slots",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
