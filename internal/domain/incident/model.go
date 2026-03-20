package incident

import (
	"time"

	"github.com/google/uuid"
)

type Severity string

const (
	Severity1 Severity = "SEV1"
	Severity2 Severity = "SEV2"
	Severity3 Severity = "SEV3"
	Severity4 Severity = "SEV4"
)

type Status string

const (
	StatusDetected   Status = "detected"
	StatusTriaging   Status = "triaging"
	StatusMitigating Status = "mitigating"
	StatusResolved   Status = "resolved"
	StatusPostMortem Status = "post_mortem"
)

// Incident represents the core entity of a system failure.
type Incident struct {
	ID            uuid.UUID      `json:"id"`
	OrgID         uuid.UUID      `json:"org_id"`
	Title         string         `json:"title"`
	Severity      Severity       `json:"severity"`
	Status        Status         `json:"status"`
	Summary       string         `json:"summary,omitempty"`
	Impact        string         `json:"impact,omitempty"`
	SourceAlertID string         `json:"source_alert_id,omitempty"`
	CreatedByID   uuid.UUID      `json:"created_by_id"`
	StartedAt     time.Time      `json:"started_at"`
	DetectedAt    time.Time      `json:"detected_at"`
	ResolvedAt    *time.Time     `json:"resolved_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	Version       int            `json:"version"` // For optimistic locking
}

// Repository defines the persistence interface for Incidents.
// This interface allows for clean separation of domain logic and data access.
type Repository interface {
	Create(incident *Incident) error
	GetByID(id uuid.UUID) (*Incident, error)
	Update(incident *Incident) error
	List(orgID uuid.UUID, status *Status) ([]*Incident, error)
}
