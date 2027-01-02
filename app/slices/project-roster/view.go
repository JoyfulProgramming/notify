package projectroster

import (
	"cmp"
	"slices"

	"notify/app/events"
)

type project struct {
	ID        string
	Number    int
	Shorthand string
	Name      string
	Colour    string
}

// fold keeps the projects that exist, ordered by number. It never changes the
// slice it is given.
func fold(roster []project, e events.Event) []project {
	switch e := e.(type) {
	case events.ProjectCreated:
		next := append(without(roster, e.ProjectID), project{
			ID: e.ProjectID, Number: e.Number, Shorthand: e.Shorthand, Name: e.Name, Colour: e.Colour,
		})
		slices.SortFunc(next, func(a, b project) int { return cmp.Compare(a.Number, b.Number) })
		return next
	case events.ProjectDeleted:
		return without(roster, e.ProjectID)
	}
	return roster
}

// without returns a copy of the roster that lacks the given project.
func without(roster []project, id string) []project {
	return slices.DeleteFunc(slices.Clone(roster), func(p project) bool { return p.ID == id })
}
