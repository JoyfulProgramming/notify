// Package projectsettingslist is the ProjectSettingsListView slice: the user's projects.
package projectsettingslist

import (
	"context"
	_ "embed"
	"html/template"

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
