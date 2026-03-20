package timeline

import (
	"time"

	"github.com/google/uuid"
)

// EventType categorizes the types of activities in a timeline.
type EventType string

const (
	EventSeverityChange    EventType = "severity_change"
	EventActionCreated     EventType = "action_created"
	EventActionClaimed     EventType = "action_claimed"
	EventActionCompleted   EventType = "action_completed"
	EventParticipantJoined EventType = "participant_joined"
	EventNoteAdded         EventType = "note_added"
	EventDecisionMade      EventType = "decision_made"
	EventStatusChange      EventType = "status_change"
)

// TimelineEvent represents a single entry in the incident's history.
type TimelineEvent struct {
	ID          uuid.UUID   `json:"id"`
	IncidentID  uuid.UUID   `json:"incident_id"`
	EventType   EventType   `json:"event_type"`
	ActorID     *uuid.UUID  `json:"actor_id,omitempty"`
	Payload     interface{} `json:"payload"`      // Flexible JSON payload
	CreatedAt   time.Time   `json:"created_at"`
	SequenceNum int64       `json:"sequence_num"` // Deterministic ordering
}

// Repository defines the persistence interface for TimelineEvents.
type Repository interface {
	Append(event *TimelineEvent) error
	ListByIncident(incidentID uuid.UUID) ([]*TimelineEvent, error)
}
