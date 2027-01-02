package createprojectscreen

import (
	"slices"
	"strings"
	"time"
)

type schedule struct {
	ID      string
	Name    string
	Summary string // when it is active, "" if always
	Default bool
}

// timeSlot is when a schedule is active on one day.
type timeSlot struct {
	day        time.Weekday
	start, end string // 24h HH:mm
}

var (
	weekdays = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
	weekend  = []time.Weekday{time.Saturday, time.Sunday}
	everyDay = slices.Concat(weekdays, weekend)
)

// allSchedules is the fixed list of presets, in the screen's order, until
// schedules can be created.
var allSchedules = []schedule{
	{ID: "evenings", Name: "Evenings", Summary: summarize(on(everyDay, "18:00", "21:00")), Default: true},
	{ID: "weekends", Name: "Weekends", Summary: summarize(on(weekend, "00:00", "23:59"))},
	{ID: "business-hours", Name: "Business Hours", Summary: summarize(on(weekdays, "09:00", "17:00"))},
	{ID: "lunch", Name: "Lunch", Summary: summarize(on(everyDay, "12:30", "13:20"))},
	{ID: "waking-hours", Name: "Waking Hours", Summary: summarize(on(everyDay, "07:00", "23:00"))},
	{ID: "any-time", Name: "Any Time"},
}

// on returns the same hours on each of the days.
func on(days []time.Weekday, start, end string) []timeSlot {
	slots := make([]timeSlot, len(days))
	for i, day := range days {
		slots[i] = timeSlot{day, start, end}
	}
	return slots
}

// summarize describes slots in a few words, such as "Mon - Fri, 9am - 5pm". The
// slots must be consecutive days with the same hours, as every preset's are.
func summarize(slots []timeSlot) string {
	if len(slots) == 0 {
		return ""
	}
	first, last := slots[0], slots[len(slots)-1]
	days := "daily"
	if len(slots) < len(everyDay) {
		days = first.day.String()[:3] + " - " + last.day.String()[:3]
	}
	if first.start == "00:00" && first.end == "23:59" {
		return days + ", all day"
	}
	return days + ", " + clock(first.start) + " - " + clock(first.end)
}

// clock turns "13:20" into "1:20pm".
func clock(hhmm string) string {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return hhmm
	}
	return strings.Replace(t.Format("3:04pm"), ":00", "", 1)
}
