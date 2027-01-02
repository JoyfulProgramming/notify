// Package createprojectsettingslist is the ProjectSettingsListView slice: the user's projects.
package createprojectsettingslist

import (
	"cmp"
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
	readModel, err := kit.NewReadModel(ctx, d, nil, applyEvent, events.ProjectCreated{}, events.ProjectDeleted{})
	if err != nil {
		return err
	}
	d.Routes.Handle("GET /projects", kit.LivePage(readModel, "Your Projects", view))
	return nil
}

type projectSettingsList []project

type project struct {
	ID        string
	Number    int
	Shorthand string
	Name      string
	Colour    string
}

// applyEvent returns the projects after e, without modifying the given list.
func applyEvent(projects projectSettingsList, e events.Event) projectSettingsList {
	switch e := e.(type) {
	case events.ProjectCreated:
		return projects.
			removeProject(e.ProjectID).
			addProject(project{
				ID: e.ProjectID, Number: e.Number, Shorthand: e.Shorthand, Name: e.Name, Colour: e.Colour,
			}).
			sortByNumber()
	case events.ProjectDeleted:
		return projects.removeProject(e.ProjectID)
	}
	return projects
}

func (projects projectSettingsList) removeProject(id string) projectSettingsList {
	return slices.DeleteFunc(slices.Clone(projects), func(p project) bool { return p.ID == id })
}

func (projects projectSettingsList) addProject(p project) projectSettingsList {
	return append(slices.Clone(projects), p)
}

func (projects projectSettingsList) sortByNumber() projectSettingsList {
	return slices.SortedFunc(slices.Values(projects), func(a, b project) int { return cmp.Compare(a.Number, b.Number) })
}
