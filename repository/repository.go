package repository

import (
	"context"
	"database/sql"
	"mediasec/db/generated"
	"mediasec/entities"
)

type MediaSourceRepository struct {
	q *generated.Queries
}

func NewMediaSourceRepository(q *generated.Queries) *MediaSourceRepository {
	return &MediaSourceRepository{q: q}
}

func (r *MediaSourceRepository) GetAll() []entities.MediaSource {
	rows, err := r.q.GetAllSources(context.Background())
	if err != nil {
		return nil
	}
	var result []entities.MediaSource
	for _, row := range rows {
		result = append(result, entities.MediaSource{
			ID: int(row.ID), FullName: row.FullName,
			URL: row.Url, TrustLevel: row.TrustLevel, IsBlocked: row.IsBlocked,
		})
	}
	return result
}

func (r *MediaSourceRepository) FindByID(id int) (entities.MediaSource, bool) {
	row, err := r.q.FindSourceByID(context.Background(), int32(id))
	if err != nil {
		return entities.MediaSource{}, false
	}
	return entities.MediaSource{
		ID: int(row.ID), FullName: row.FullName,
		URL: row.Url, TrustLevel: row.TrustLevel, IsBlocked: row.IsBlocked,
	}, true
}

func (r *MediaSourceRepository) Create(fullName, url, trustLevel string) entities.MediaSource {
	row, _ := r.q.CreateSource(context.Background(), generated.CreateSourceParams{
		FullName: fullName, Url: url, TrustLevel: trustLevel,
	})
	return entities.MediaSource{
		ID: int(row.ID), FullName: row.FullName,
		URL: row.Url, TrustLevel: row.TrustLevel,
	}
}

func (r *MediaSourceRepository) Block(id int) bool {
	n, _ := r.q.BlockSource(context.Background(), int32(id))
	return n > 0
}

type PublicationRepository struct {
	q *generated.Queries
}

func NewPublicationRepository(q *generated.Queries) *PublicationRepository {
	return &PublicationRepository{q: q}
}

func (r *PublicationRepository) GetAll() []entities.Publication {
	rows, _ := r.q.GetAllPublications(context.Background())
	var result []entities.Publication
	for _, row := range rows {
		result = append(result, entities.Publication{
			ID: int(row.ID), Title: row.Title,
			URL: row.Url, SourceID: int(row.SourceID), Status: row.Status,
		})
	}
	return result
}

func (r *PublicationRepository) FindByID(id int) (entities.Publication, bool) {
	row, err := r.q.FindPublicationByID(context.Background(), int32(id))
	if err != nil {
		return entities.Publication{}, false
	}
	return entities.Publication{
		ID: int(row.ID), Title: row.Title,
		URL: row.Url, SourceID: int(row.SourceID), Status: row.Status,
	}, true
}

func (r *PublicationRepository) Create(title, url string, sourceID int) entities.Publication {
	row, _ := r.q.CreatePublication(context.Background(), generated.CreatePublicationParams{
		Title: title, Url: url, SourceID: int32(sourceID),
	})
	return entities.Publication{
		ID: int(row.ID), Title: row.Title,
		URL: row.Url, SourceID: int(row.SourceID), Status: row.Status,
	}
}

func (r *PublicationRepository) UpdateStatus(id int, status string) error {
	_, err := r.q.UpdatePublicationStatus(context.Background(), generated.UpdatePublicationStatusParams{
		Status: status, ID: int32(id),
	})
	return err
}

type IncidentRepository struct {
	q *generated.Queries
}

func NewIncidentRepository(q *generated.Queries) *IncidentRepository {
	return &IncidentRepository{q: q}
}

func (r *IncidentRepository) GetAll() []entities.Incident {
	rows, _ := r.q.GetAllIncidents(context.Background())
	var result []entities.Incident
	for _, row := range rows {
		result = append(result, entities.Incident{
			ID: int(row.ID), Category: row.Category,
			Description: row.Descript, Severity: row.Severity,
			PublicationID: int(row.PublicationID.Int32),
		})
	}
	return result
}

func (r *IncidentRepository) FindByID(id int) (entities.Incident, bool) {
	row, err := r.q.FindIncidentByID(context.Background(), int32(id))
	if err != nil {
		return entities.Incident{}, false
	}
	return entities.Incident{
		ID: int(row.ID), Category: row.Category,
		Description: row.Descript, Severity: row.Severity,
		PublicationID: int(row.PublicationID.Int32),
	}, true
}

func (r *IncidentRepository) Create(category, description, severity string, publicationID int) entities.Incident {
	row, _ := r.q.CreateIncident(context.Background(), generated.CreateIncidentParams{
		Category: category, Descript: description,
		Severity: severity, PublicationID: sql.NullInt32{Int32: int32(publicationID), Valid: true},
	})
	return entities.Incident{
		ID: int(row.ID), Category: row.Category,
		Description: row.Descript, Severity: row.Severity,
	}
}

func (r *IncidentRepository) UpdateSeverity(id int, severity string) bool {
	n, _ := r.q.UpdateIncidentSeverity(context.Background(), generated.UpdateIncidentSeverityParams{
		Severity: severity, ID: int32(id),
	})
	return n > 0
}
