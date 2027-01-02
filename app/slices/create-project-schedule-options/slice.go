// Package createprojectscheduleoptions is the ScheduleOptionsView slice: the schedules a project can have.
package createprojectscheduleoptions

import (
	"context"
	_ "embed"
	"html/template"

	"notify/app/kit"
)

//go:embed view.html
var viewHTML string

var view = template.Must(template.New("view").Parse(viewHTML))

// Register wires the slice into the app.
func Register(_ context.Context, d kit.Deps) error {
	d.Routes.Handle("GET /schedules", kit.LivePage(kit.NewFixedReadModel(allSchedules), "Schedules", view))
	return nil
}

type scheduleOptions []schedule

type schedule struct {
	ID   string
	Name string
	// AlwaysActive means the schedule matches at any time, so it has no time slots.
	AlwaysActive bool
}

// allSchedules is the fixed list of presets, until schedules can be created.
var allSchedules = scheduleOptions{
	{ID: "any-time", Name: "Any Time", AlwaysActive: true},
	{ID: "waking-hours", Name: "Waking Hours"},
	{ID: "lunch", Name: "Lunch"},
	{ID: "business-hours", Name: "Business Hours"},
	{ID: "evenings", Name: "Evenings"},
	{ID: "weekends", Name: "Weekends"},
}
