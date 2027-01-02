package projectsettingslist

import (
	"cmp"
	"slices"

	"notify/app/events"
)

// projectSettingsList is the ProjectSettingsListView view model on the board: the
// projects that exist, ordered by number.
type projectSettingsList []project

// project is one row of the view. Its fields are the view model's fields.
type project struct {
	ID        string // projectId on the board
	Number    int
	Shorthand string
	Name      string
	Colour    string
}

// applyEvent returns the view as it is after one more event. It never changes
// the view it is given.
func applyEvent(view projectSettingsList, e events.Event) projectSettingsList {
	switch e := e.(type) {
	case events.ProjectCreated:
		next := append(removeProject(view, e.ProjectID), project{
			ID: e.ProjectID, Number: e.Number, Shorthand: e.Shorthand, Name: e.Name, Colour: e.Colour,
		})
		slices.SortFunc(next, func(a, b project) int { return cmp.Compare(a.Number, b.Number) })
		return next
	case events.ProjectDeleted:
		return removeProject(view, e.ProjectID)
	}
	return view
}

// removeProject returns a copy of the view that lacks the given project.
func removeProject(view projectSettingsList, id string) projectSettingsList {
	return slices.DeleteFunc(slices.Clone(view), func(p project) bool { return p.ID == id })
}
