// Package projectsettingslist is the ProjectSettingsListView slice: the user's projects.
package projectsettingslist

import (
	"cmp"
	"context"
	_ "embed"
	"html/template"
	"slices"

	"notify/app/events"
	"notify/app/kit"
)

//go:embed page.html
var pageHTML string

var page = template.Must(template.New("page").Parse(pageHTML))

// Register wires the slice into the app.
func Register(ctx context.Context, d kit.Deps) error {
	readModel, err := kit.NewReadModel(ctx, d, nil, applyEvent, events.ProjectCreated{}, events.ProjectDeleted{})
	if err != nil {
		return err
	}
	d.Routes.Handle("GET /projects", kit.LivePage(readModel, "Your Projects", page))
	return nil
}

// projectSettingsList is the ProjectSettingsListView read model on the board: the
// projects that exist, ordered by number.
type projectSettingsList []project

// project is one row of the list. Its fields are the read model's fields.
type project struct {
	ID        string // projectId on the board
	Number    int
	Shorthand string
	Name      string
	Colour    string
}

// applyEvent returns the projects as they are after one more event. It never
// changes the list it is given.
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

// removeProject returns a copy of the list that lacks the given project.
func (projects projectSettingsList) removeProject(id string) projectSettingsList {
	return slices.DeleteFunc(slices.Clone(projects), func(p project) bool { return p.ID == id })
}

// addProject returns a copy of the list with the project at the end.
func (projects projectSettingsList) addProject(p project) projectSettingsList {
	return append(slices.Clone(projects), p)
}

// sortByNumber returns a copy of the list ordered by project number.
func (projects projectSettingsList) sortByNumber() projectSettingsList {
	return slices.SortedFunc(slices.Values(projects), func(a, b project) int { return cmp.Compare(a.Number, b.Number) })
}
