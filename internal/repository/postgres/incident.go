package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/srikar298/incident-commander/internal/domain/incident"
)

type incidentRepository struct {
	db *DB
}

// NewIncidentRepository creates a new PostgreSQL implementation of the incident.Repository.
func NewIncidentRepository(db *DB) incident.Repository {
	return &incidentRepository{db: db}
}

func (r *incidentRepository) Create(inc *incident.Incident) error {
	query := `
		INSERT INTO incidents (
			id, org_id, title, severity, status, summary, impact, 
			source_alert_id, created_by_id, started_at, detected_at, version
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.Pool.Exec(context.Background(), query,
		inc.ID, inc.OrgID, inc.Title, inc.Severity, inc.Status,
		inc.Summary, inc.Impact, inc.SourceAlertID, inc.CreatedByID,
		inc.StartedAt, inc.DetectedAt, inc.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to create incident: %w", err)
	}
	return nil
}

func (r *incidentRepository) GetByID(id uuid.UUID) (*incident.Incident, error) {
	inc := &incident.Incident{}
	query := `
		SELECT id, org_id, title, severity, status, summary, impact, 
		       source_alert_id, created_by_id, started_at, detected_at, 
		       resolved_at, created_at, updated_at, version
		FROM incidents WHERE id = $1
	`
	err := r.db.Pool.QueryRow(context.Background(), query, id).Scan(
		&inc.ID, &inc.OrgID, &inc.Title, &inc.Severity, &inc.Status,
		&inc.Summary, &inc.Impact, &inc.SourceAlertID, &inc.CreatedByID,
		&inc.StartedAt, &inc.DetectedAt, &inc.ResolvedAt,
		&inc.CreatedAt, &inc.UpdatedAt, &inc.Version,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get incident by id: %w", err)
	}
	return inc, nil
}

func (r *incidentRepository) Update(inc *incident.Incident) error {
	query := `
		UPDATE incidents 
		SET title = $2, severity = $3, status = $4, summary = $5, 
		    impact = $6, resolved_at = $7, version = version + 1
		WHERE id = $1 AND version = $8
	`
	result, err := r.db.Pool.Exec(context.Background(), query,
		inc.ID, inc.Title, inc.Severity, inc.Status, inc.Summary,
		inc.Impact, inc.ResolvedAt, inc.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to update incident: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("incident not found or version mismatch (optimistic lock failure)")
	}

	return nil
}

func (r *incidentRepository) List(orgID uuid.UUID, status *incident.Status) ([]*incident.Incident, error) {
	// Implementation for listing with optional filters
	// To be completed in next step
	return nil, nil
}
