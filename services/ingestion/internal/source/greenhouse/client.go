package greenhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const apiBaseURL = "https://boards-api.greenhouse.io/v1/boards/"

// Client provides the Greenhouse API calls used by the adapter.
type Client interface {
	ListDepartments(ctx context.Context) ([]Department, error)
	GetJob(ctx context.Context, jobID int64) (JobDetail, error)
}

type HTTPClient struct {
	boardToken string
	httpClient *http.Client
}

func NewClient(boardToken string, httpClient *http.Client) (*HTTPClient, error) {
	if strings.TrimSpace(boardToken) == "" {
		return nil, fmt.Errorf("greenhouse board token is required")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &HTTPClient{boardToken: boardToken, httpClient: httpClient}, nil
}

func (c *HTTPClient) ListDepartments(ctx context.Context) ([]Department, error) {
	var response DepartmentResponse
	if err := c.get(ctx, "departments", &response); err != nil {
		return nil, err
	}
	return response.Departments, nil
}

func (c *HTTPClient) GetJob(ctx context.Context, jobID int64) (JobDetail, error) {
	var job JobDetail
	err := c.get(ctx, fmt.Sprintf("jobs/%d", jobID), &job)
	return job, err
}

func (c *HTTPClient) get(ctx context.Context, path string, destination any) error {
	endpoint := apiBaseURL + url.PathEscape(c.boardToken) + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("create Greenhouse request: %w", err)
	}

	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request Greenhouse API: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Greenhouse API returned %s for %s", response.Status, path)
	}
	if err := json.NewDecoder(response.Body).Decode(destination); err != nil {
		return fmt.Errorf("decode Greenhouse response for %s: %w", path, err)
	}
	return nil
}
