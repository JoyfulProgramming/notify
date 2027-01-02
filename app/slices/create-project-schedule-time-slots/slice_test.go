package createprojectscheduletimeslots_test

import (
	"net/http"
	"slices"
	"testing"

	"notify/app/kit/kittest"
	createprojectscheduletimeslots "notify/app/slices/create-project-schedule-time-slots"
)

type row struct{ day, start, end string }

func rows(s *kittest.Slice, scheduleID string) []row {
	var got []row
	page := s.Page("/schedules/" + scheduleID + "/time-slots")
	for _, slot := range page.TestID("schedule-time-slots").AllTestID("time-slot") {
		got = append(got, row{
			slot.TestID("time-slot-day").Text(), slot.TestID("time-slot-start").Text(),
			slot.TestID("time-slot-end").Text(),
		})
	}
	return got
}

func on(start, end string, days ...string) []row {
	var want []row
	for _, day := range days {
		want = append(want, row{day, start, end})
	}
	return want
}

func TestShowsTheTimesOfEachSchedule(t *testing.T) {
	weekdays := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}
	everyDay := append(slices.Clone(weekdays), "Saturday", "Sunday")
	s := kittest.Start(t, createprojectscheduletimeslots.Register)

	for id, want := range map[string][]row{
		"waking-hours":   on("07:00", "23:00", everyDay...),
		"lunch":          on("12:30", "13:20", everyDay...),
		"business-hours": on("09:00", "17:00", weekdays...),
		"evenings":       on("18:00", "21:00", everyDay...),
		"weekends":       on("00:00", "23:59", "Saturday", "Sunday"),
	} {
		if got := rows(s, id); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}
}

func TestShowsNoTimesForAnyTime(t *testing.T) {
	s := kittest.Start(t, createprojectscheduletimeslots.Register)

	page := s.Page("/schedules/any-time/time-slots")

	page.TestID("no-time-slots")
}

func TestHasNoPageForAnUnknownSchedule(t *testing.T) {
	s := kittest.Start(t, createprojectscheduletimeslots.Register)

	status, _ := s.Get("/schedules/never/time-slots")

	if status != http.StatusNotFound {
		t.Errorf("status %d, want %d", status, http.StatusNotFound)
	}
}
