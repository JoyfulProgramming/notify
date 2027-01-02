// Package createprojectcolourpalette is the ProjectColourPaletteView slice: the project colours, and which are used.
package createprojectcolourpalette

import (
	"context"
	_ "embed"
	"html/template"
	"slices"

	"notify/app/events"
	"notify/app/kit"
)

//go:embed view.html
var viewHTML string

var view = template.Must(template.New("view").Parse(viewHTML))

// Register wires the slice into the app.
func Register(ctx context.Context, d kit.Deps) error {
	readModel, err := kit.NewReadModel(ctx, d, allColours, applyEvent, events.ProjectCreated{}, events.ProjectDeleted{})
	if err != nil {
		return err
	}
	d.Routes.Handle("GET /project-colours", kit.LivePage(readModel, "Project Colours", view))
	return nil
}

type projectColourPalette []colour

type colour struct {
	Order      int
	Name       string
	Hex        string
	projectIDs []string // the current projects using it
}

// Used reports whether a current project has this colour.
func (c colour) Used() bool { return len(c.projectIDs) > 0 }

// allColours is the fixed palette, in the order "Next colour" steps through it.
var allColours = projectColourPalette{
	{Order: 1, Name: "Blue", Hex: "#3b82f6"},
	{Order: 2, Name: "Green", Hex: "#10b981"},
	{Order: 3, Name: "Red", Hex: "#ef4444"},
	{Order: 4, Name: "Purple", Hex: "#8b5cf6"},
	{Order: 5, Name: "Orange", Hex: "#f97316"},
	{Order: 6, Name: "Teal", Hex: "#06b6d4"},
}

// applyEvent returns the palette after e, without modifying the given one.
func applyEvent(palette projectColourPalette, e events.Event) projectColourPalette {
	switch e := e.(type) {
	case events.ProjectCreated:
		return palette.removeProject(e.ProjectID).addProject(e.ProjectID, e.Colour)
	case events.ProjectDeleted:
		return palette.removeProject(e.ProjectID)
	}
	return palette
}

func (palette projectColourPalette) removeProject(id string) projectColourPalette {
	next := slices.Clone(palette)
	for i := range next {
		next[i].projectIDs = slices.DeleteFunc(slices.Clone(next[i].projectIDs), func(used string) bool { return used == id })
	}
	return next
}

func (palette projectColourPalette) addProject(id, name string) projectColourPalette {
	next := slices.Clone(palette)
	for i := range next {
		if next[i].Name == name {
			next[i].projectIDs = append(slices.Clone(next[i].projectIDs), id)
		}
	}
	return next
}
