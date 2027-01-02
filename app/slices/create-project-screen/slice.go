// Package createprojectscreen is the Create Project screen slice: the form for a
// new project. The commands it sends belong to other slices.
package createprojectscreen

import (
	"context"
	_ "embed"
	"html/template"
	"maps"
	"net/http"

	"notify/app/events"
	"notify/app/kit"
)

//go:embed view.html
var viewHTML string

var view = template.Must(template.New("view").Parse(viewHTML))

// Register wires the slice into the app.
func Register(ctx context.Context, d kit.Deps) error {
	readModel, err := kit.NewReadModel(ctx, d, projects{}, applyEvent, events.ProjectCreated{}, events.ProjectDeleted{})
	if err != nil {
		return err
	}
	d.Routes.Handle("GET /projects/new", kit.LivePageFor(readModel, "Create Project", view, newForm))
	return nil
}

// projects holds the current projects, by ID.
type projects map[string]project

type project struct {
	Number int
	Colour string // a palette name
}

// applyEvent returns the projects after e, without modifying the given ones.
func applyEvent(current projects, e events.Event) projects {
	next := maps.Clone(current)
	switch e := e.(type) {
	case events.ProjectCreated:
		next[e.ProjectID] = project{Number: e.Number, Colour: e.Colour}
	case events.ProjectDeleted:
		delete(next, e.ProjectID)
	}
	return next
}

const maxProjects = 6

// paletteNames is the fixed palette, in order.
var paletteNames = []string{"Blue", "Green", "Red", "Purple", "Orange", "Teal"}

type form struct {
	Used, Max int
	Full      bool
	Number    int    // the number the new project will take
	Selected  string // the colour it will take
	Colours   []colour
	Schedules []schedule
}

type colour struct {
	Name     string
	Used     bool
	Selected bool
}

func newForm(current projects, _ *http.Request) (form, bool) {
	numbers, colours := map[int]bool{}, map[string]bool{}
	for _, p := range current {
		numbers[p.Number], colours[p.Colour] = true, true
	}
	f := form{Used: len(current), Max: maxProjects, Full: len(current) >= maxProjects, Number: 1, Schedules: allSchedules}
	for numbers[f.Number] {
		f.Number++
	}
	for _, name := range paletteNames {
		c := colour{Name: name, Used: colours[name]}
		if !c.Used && f.Selected == "" {
			c.Selected, f.Selected = true, name
		}
		f.Colours = append(f.Colours, c)
	}
	return f, true
}
