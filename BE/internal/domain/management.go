package domain

import (
	"time"

	"github.com/google/uuid"
)

type ManagementGrant struct {
	UserID    uuid.UUID  `db:"user_id" json:"user_id"`
	Profile   string     `db:"profile" json:"profile"`
	ProjectID *uuid.UUID `db:"project_id" json:"project_id"`
}

type ManagementChange struct {
	UserID       uuid.UUID  `db:"user_id" json:"user_id"`
	Profile      *string    `db:"profile" json:"profile"`
	ProjectID    *uuid.UUID `db:"project_id" json:"project_id"`
	TeamID       *uuid.UUID `db:"team_id" json:"team_id"`
	PreviousRole *string    `db:"previous_role" json:"previous_role"`
	NextRole     *string    `db:"next_role" json:"next_role"`
	ActorID      *uuid.UUID `db:"actor_id" json:"actor_id"`
	Granted      *bool      `db:"granted" json:"granted"`
	ChangedAt    time.Time  `db:"changed_at" json:"changed_at"`
}

func (g ManagementGrant) Valid() bool {
	switch g.Profile {
	case "pm", "account":
		return g.ProjectID != nil && *g.ProjectID != uuid.Nil
	case "timesheets", "personnel", "commercial", "send", "confirm", "backoffice", "direction":
		return g.ProjectID == nil
	}
	return false
}
