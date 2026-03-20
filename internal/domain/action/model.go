package action

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusProposed   Status = "proposed"
	StatusClaimed    Status = "claimed"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusAbandoned  Status = "abandoned"
)

// Action represents an individual task taken during an incident.
type Action struct {
	ID          uuid.UUID  `json:"id"`
	IncidentID  uuid.UUID  `json:"incident_id"`
	Title       string     `json:"title"`
	Description string     `json:"description,omitempty"`
	Status      Status     `json:"status"`
	OwnerID     *uuid.UUID `json:"owner_id,omitempty"`
	CreatedByID uuid.UUID  `json:"created_by_id"`
	Result      string     `json:"result,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	ClaimedAt   *time.Time `json:"claimed_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Version     int        `json:"version"` // For optimistic locking
}

// Repository defines the persistence interface for Actions.
type Repository interface {
	Create(action *Action) error
	GetByID(id uuid.UUID) (*Action, error)
	Update(action *Action) error
	ListByIncident(incidentID uuid.UUID) ([]*Action, error)
	Claim(id uuid.UUID, userID uuid.UUID) error // Needs to use Redis lock + Postgres update
}
