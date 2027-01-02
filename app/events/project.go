package events

import "time"

func init() {
	register[ProjectCreated]()
	register[ProjectDeleted]()
}

// ProjectCreated records a new project. Colour is a palette name such as "Blue".
type ProjectCreated struct {
	ProjectID  string    `json:"projectId"`
	Number     int       `json:"number"`
	Shorthand  string    `json:"shorthand"`
	Name       string    `json:"name"`
	Colour     string    `json:"colour"`
	ScheduleID string    `json:"scheduleId"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (ProjectCreated) EventType() string { return "ProjectCreated" }
func (ProjectCreated) Stream() string    { return "project" }

func (e ProjectCreated) Validate() error {
	return required(e.EventType(),
		field{"projectId", e.ProjectID == ""},
		field{"number", e.Number < 1},
		field{"shorthand", e.Shorthand == ""},
		field{"name", e.Name == ""},
		field{"colour", e.Colour == ""},
		field{"scheduleId", e.ScheduleID == ""},
		field{"createdAt", e.CreatedAt.IsZero()},
	)
}

// ProjectDeleted records that a project is gone. Its short code may be reused.
type ProjectDeleted struct {
	ProjectID string    `json:"projectId"`
	Shorthand string    `json:"shorthand"`
	Name      string    `json:"name"`
	DeletedAt time.Time `json:"deletedAt"`
}

func (ProjectDeleted) EventType() string { return "ProjectDeleted" }
func (ProjectDeleted) Stream() string    { return "project" }

func (e ProjectDeleted) Validate() error {
	return required(e.EventType(),
		field{"projectId", e.ProjectID == ""},
		field{"shorthand", e.Shorthand == ""},
		field{"name", e.Name == ""},
		field{"deletedAt", e.DeletedAt.IsZero()},
	)
}
