package greenhouse

import (
	"context"
	"fmt"
	"strings"

	"github.com/mohit/jarvis-recruit/services/ingestion/internal/source"
)

type Adapter struct {
	client  Client
	company string
}

func NewAdapter(client Client, company string) (*Adapter, error) {
	if client == nil {
		return nil, fmt.Errorf("greenhouse client is required")
	}
	return &Adapter{client: client, company: company}, nil
}

var _ source.Adapter = (*Adapter)(nil)

func (a *Adapter) Fetch(ctx context.Context) ([]source.Listing, error) {
	departments, err := a.client.ListDepartments(ctx)
	if err != nil {
		return nil, fmt.Errorf("list Greenhouse departments: %w", err)
	}

	listings := make([]source.Listing, 0)
	seen := make(map[int64]bool)
	for _, department := range departments {
		if !isEngineeringDepartment(department.Name) {
			continue
		}
		for _, job := range department.Jobs {
			if seen[job.ID] {
				continue
			}
			seen[job.ID] = true
			jobDetail, err := a.client.GetJob(ctx, job.ID)
			if err != nil {
				return nil, fmt.Errorf("get Greenhouse job %d: %w", job.ID, err)
			}
			externalID := fmt.Sprintf("%d", jobDetail.ID)
			listings = append(listings, source.Listing{
				ExternalID:  &externalID,
				Company:     a.company,
				Title:       jobDetail.Title,
				Description: jobDetail.Content,
				Location:    jobDetail.Location.Name,
				OriginalURL: jobDetail.AbsoluteURL,
			})
		}
	}
	return listings, nil
}

func isEngineeringDepartment(name string) bool {
	name = strings.ToLower(name)
	return strings.Contains(name, "engineering") ||
		strings.Contains(name, "software") ||
		strings.Contains(name, "technology") ||
		strings.Contains(name, "tech")
}
