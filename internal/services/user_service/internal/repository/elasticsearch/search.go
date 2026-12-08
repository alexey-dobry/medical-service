package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/google/uuid"
)

func (r *Repository) AddDoctor(ctx context.Context, doctorData model.DoctorSearchParams) error {
	doc := map[string]interface{}{
		"id":          doctorData.ID,
		"first_name":  doctorData.FirstName,
		"middle_name": doctorData.MiddleName,
		"last_name":   doctorData.LastName,
		"sex":         doctorData.Sex,
		"specialty":   doctorData.Specialty,
		"services":    doctorData.Services,
	}

	body, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("addDoctor: marshal document: %w", err)
	}

	res, err := r.db.Client.Index(
		r.index,
		bytes.NewReader(body),
		r.db.Client.Index.WithDocumentID(doctorData.ID),
		r.db.Client.Index.WithContext(ctx),
		r.db.Client.Index.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("addDoctor: index request: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("addDoctor: elasticsearch error [%s]", res.Status())
	}

	return nil
}

func (r *Repository) DeleteDoctor(ctx context.Context, ID uuid.UUID) error {
	res, err := r.db.Client.Delete(
		r.index,
		ID.String(),
		r.db.Client.Delete.WithContext(ctx),
		r.db.Client.Delete.WithRefresh("true"),
	)
	if err != nil {
		return fmt.Errorf("deleteDoctor: delete request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return repository.ErrNotFound
	}

	if res.IsError() {
		return fmt.Errorf("deleteDoctor: elasticsearch error [%s]", res.Status())
	}

	return nil

}

func (r *Repository) SearchDoctor(ctx context.Context, searchParams model.DoctorSearchParams) ([]uuid.UUID, error) {
	query := buildSearchQuery(searchParams)
	body, err := json.Marshal(query)
	if err != nil {
		return nil, fmt.Errorf("searchDoctor: marshal query: %w", err)
	}

	res, err := r.db.Client.Search(
		r.db.Client.Search.WithIndex(r.index),
		r.db.Client.Search.WithBody(bytes.NewReader(body)),
		r.db.Client.Search.WithContext(ctx),
	)
	if err != nil {
		return nil, fmt.Errorf("searchDoctor: search request: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("searchDoctor: elasticsearch error [%s]", res.Status())
	}

	var result struct {
		Hits struct {
			Hits []struct {
				Source struct {
					ID string `json:"id"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("searchDoctor: decode response: %w", err)
	}

	ids := make([]uuid.UUID, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		id, err := uuid.Parse(hit.Source.ID)
		if err != nil {
			return nil, fmt.Errorf("searchDoctor: parse uuid %q: %w", hit.Source.ID, err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}

// buildSearchQuery объединяет каждый заданный фильтр через AND (bool.must):
// "specialty=cardiologist&sex=F" не должен возвращать всех женщин-врачей плюс
// всех кардиологов. Текстовые поля используют нечёткое совпадение, ключевые — точные термы.
func buildSearchQuery(p model.DoctorSearchParams) map[string]interface{} {
	var must []map[string]interface{}

	addTerm := func(field, value string) {
		if strings.TrimSpace(value) != "" {
			must = append(must, map[string]interface{}{
				"term": map[string]interface{}{field: value},
			})
		}
	}

	addMatch := func(field, value string) {
		if strings.TrimSpace(value) != "" {
			must = append(must, map[string]interface{}{
				"match": map[string]interface{}{
					field: map[string]interface{}{
						"query":     value,
						"fuzziness": "AUTO",
					},
				},
			})
		}
	}

	addTerm("id", p.ID)
	addTerm("sex", p.Sex)
	addMatch("first_name", p.FirstName)
	addMatch("middle_name", p.MiddleName)
	addMatch("last_name", p.LastName)
	addMatch("specialty", p.Specialty)

	for _, svc := range p.Services {
		if strings.TrimSpace(svc) != "" {
			must = append(must, map[string]interface{}{
				"match": map[string]interface{}{
					"services": map[string]interface{}{
						"query":     svc,
						"fuzziness": "AUTO",
					},
				},
			})
		}
	}

	if len(must) == 0 {
		return map[string]interface{}{
			"query": map[string]interface{}{
				"match_all": map[string]interface{}{},
			},
		}
	}

	return map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": must,
			},
		},
	}
}
