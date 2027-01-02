// Package createprojectscheduletimeslots is the ScheduleTimeSlotsView slice: when a schedule is active.
package createprojectscheduletimeslots

import (
	"context"
	_ "embed"
	"html/template"
	"net/http"
	"time"

	"notify/app/kit"
)

//go:embed view.html
var viewHTML string

var view = template.Must(template.New("view").Parse(viewHTML))

// Register wires the slice into the app.
func Register(_ context.Context, d kit.Deps) error {
	readModel := kit.NewFixedReadModel(allTimeSlots)
	d.Routes.Handle("GET /schedules/{scheduleId}/time-slots",
		kit.LivePageFor(readModel, "Schedule Times", view, findSchedule))
	return nil
}

// scheduleTimeSlots holds the time slots of each schedule, by schedule ID.
type scheduleTimeSlots map[string][]timeSlot

// timeSlot is when a schedule is active on one day, in the user's own timezone.
type timeSlot struct {
	DayOfWeek time.Weekday
	StartTime string // 24h HH:mm
	EndTime   string // 24h HH:mm, after StartTime
}

type schedule struct {
	ID    string
	Slots []timeSlot
}

var (
	weekdays = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
	weekend  = []time.Weekday{time.Saturday, time.Sunday}
	everyDay = append(append([]time.Weekday{}, weekdays...), weekend...)
)

// allTimeSlots is fixed until schedules can be created.
var allTimeSlots = scheduleTimeSlots{
	"any-time":       nil, // always active, so it has no slots
	"waking-hours":   on(everyDay, "07:00", "23:00"),
	"lunch":          on(everyDay, "12:30", "13:20"),
	"business-hours": on(weekdays, "09:00", "17:00"),
	"evenings":       on(everyDay, "18:00", "21:00"),
	"weekends":       on(weekend, "00:00", "23:59"),
}

// on returns the same hours on each of the days.
func on(days []time.Weekday, start, end string) []timeSlot {
	slots := make([]timeSlot, len(days))
	for i, day := range days {
		slots[i] = timeSlot{DayOfWeek: day, StartTime: start, EndTime: end}
	}
	return slots
}

func findSchedule(all scheduleTimeSlots, r *http.Request) (schedule, bool) {
	id := r.PathValue("scheduleId")
	slots, ok := all[id]
	return schedule{ID: id, Slots: slots}, ok
}
