package tracker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/version-1/tasq/internal/issue/domain/entity"
)

type Client struct {
	baseURL string
	client  *http.Client
}

type upsertWorkflowRequest struct {
	Frontmatter json.RawMessage `json:"frontmatter"`
	Body        string          `json:"body"`
	Checksum    string          `json:"checksum"`
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  http.DefaultClient,
	}
}

func (c *Client) AllProjects(ctx context.Context) ([]entity.Project, error) {
	var output []entity.Project
	err := c.request(ctx, http.MethodGet, "/api/v1/projects?includeArchived=true", nil, &output)
	return output, err
}

func (c *Client) Projects(ctx context.Context) ([]entity.Project, error) {
	var output []entity.Project
	if err := c.request(ctx, http.MethodGet, "/api/v1/projects", nil, &output); err != nil {
		return nil, err
	}
	return output, nil
}

func (c *Client) Issue(ctx context.Context, id int64) (entity.Issue, error) {
	var output entity.Issue
	if err := c.request(ctx, http.MethodGet, fmt.Sprintf("/api/v1/issues/%d", id), nil, &output); err != nil {
		return entity.Issue{}, err
	}
	return output, nil
}

func (c *Client) Project(ctx context.Context, id int64) (entity.Project, error) {
	var output entity.Project
	if err := c.request(ctx, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d", id), nil, &output); err != nil {
		return entity.Project{}, err
	}
	return output, nil
}

func (c *Client) Workflow(ctx context.Context, projectID int64) (entity.ProjectWorkflow, bool, error) {
	var output entity.ProjectWorkflow
	found, err := c.requestOptional(ctx, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/workflow", projectID), nil, &output)
	if err != nil {
		return entity.ProjectWorkflow{}, false, err
	}
	if !found {
		return entity.ProjectWorkflow{}, false, nil
	}
	return output, true, nil
}

func (c *Client) UpsertWorkflow(ctx context.Context, projectID int64, input entity.UpsertProjectWorkflowInput) (entity.ProjectWorkflow, error) {
	var output entity.ProjectWorkflow
	request := upsertWorkflowRequest{
		Frontmatter: json.RawMessage(input.FrontmatterJSON),
		Body:        input.Body,
		Checksum:    input.Checksum,
	}
	if err := c.request(ctx, http.MethodPut, fmt.Sprintf("/api/v1/projects/%d/workflow", projectID), request, &output); err != nil {
		return entity.ProjectWorkflow{}, err
	}
	return output, nil
}

func (c *Client) UpdateIssue(ctx context.Context, id int64, input entity.UpdateIssueInput) (entity.Issue, error) {
	var output entity.Issue
	if err := c.request(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/issues/%d", id), input, &output); err != nil {
		return entity.Issue{}, err
	}
	return output, nil
}

func (c *Client) CreateComment(ctx context.Context, issueID int64, input entity.CreateCommentInput) (entity.Comment, error) {
	var output entity.Comment
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("/api/v1/issues/%d/comments", issueID), input, &output); err != nil {
		return entity.Comment{}, err
	}
	return output, nil
}

func (c *Client) CompleteAutoOK(ctx context.Context, issueID int64, input entity.AutoOKResultInput) (entity.Issue, error) {
	var output entity.Issue
	if err := c.request(ctx, http.MethodPost, fmt.Sprintf("/api/v1/issues/%d/auto-ok-result", issueID), input, &output); err != nil {
		return entity.Issue{}, err
	}
	return output, nil
}

func (c *Client) ClaimAutoOK(ctx context.Context, issueID int64, generation int64) (entity.Issue, error) {
	return c.CompleteAutoOK(ctx, issueID, entity.AutoOKResultInput{Generation: generation, Phase: entity.AutoOKResultPhaseClaim})
}

func (c *Client) ChangeRequestsByIssueID(ctx context.Context, issueID int64, status entity.ChangeRequestStatus, limit int) ([]entity.ChangeRequest, error) {
	query := url.Values{}
	if status != "" {
		query.Set("status", string(status))
	}
	if limit > 0 {
		query.Set("limit", fmt.Sprintf("%d", limit))
	}
	path := fmt.Sprintf("/api/v1/issues/%d/change-requests", issueID)
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var output []entity.ChangeRequest
	if err := c.request(ctx, http.MethodGet, path, nil, &output); err != nil {
		return nil, err
	}
	return output, nil
}

func (c *Client) UpdateChangeRequest(ctx context.Context, id int64, input entity.UpdateChangeRequestInput) (entity.ChangeRequest, error) {
	var output entity.ChangeRequest
	if err := c.request(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/change-requests/%d", id), input, &output); err != nil {
		return entity.ChangeRequest{}, err
	}
	return output, nil
}

func (c *Client) ProjectIssues(ctx context.Context, id int64) ([]entity.Issue, error) {
	var output []entity.Issue
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("/api/v1/issues?project_id=%d", id), nil, &output)
	return output, err
}

func (c *Client) Issues(ctx context.Context) ([]entity.Issue, error) {
	var output []entity.Issue
	if err := c.request(ctx, http.MethodGet, "/api/v1/issues", nil, &output); err != nil {
		return nil, err
	}
	return output, nil
}

func (c *Client) IssuesByStates(ctx context.Context, states []string) ([]entity.Issue, error) {
	if len(states) == 0 {
		return []entity.Issue{}, nil
	}
	query := url.Values{}
	query.Set("states", strings.Join(states, ","))

	var output []entity.Issue
	if err := c.request(ctx, http.MethodGet, "/api/v1/issues?"+query.Encode(), nil, &output); err != nil {
		return nil, err
	}
	return output, nil
}

func (c *Client) Queue(ctx context.Context) (entity.Queue, error) {
	var output entity.Queue
	if err := c.request(ctx, http.MethodGet, "/api/v1/queue?include_auto_merge=true", nil, &output); err != nil {
		return entity.Queue{}, err
	}
	return output, nil
}

type IssueState struct {
	ID     int64         `json:"id"`
	Status entity.Status `json:"status"`
}

func (c *Client) IssueStatesByIDs(ctx context.Context, ids []int64) ([]IssueState, error) {
	if len(ids) == 0 {
		return []IssueState{}, nil
	}
	var output []IssueState
	if err := c.request(ctx, http.MethodPost, "/api/v1/issues/states", map[string][]int64{
		"ids": ids,
	}, &output); err != nil {
		return nil, err
	}
	return output, nil
}

func (c *Client) request(ctx context.Context, method string, path string, input any, output any) error {
	resp, err := c.do(ctx, method, path, input)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return responseError(method, path, resp)
	}
	return decodeData(resp.Body, output)
}

func (c *Client) requestOptional(ctx context.Context, method string, path string, input any, output any) (bool, error) {
	resp, err := c.do(ctx, method, path, input)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, responseError(method, path, resp)
	}
	if err := decodeData(resp.Body, output); err != nil {
		return false, err
	}
	return true, nil
}

func (c *Client) do(ctx context.Context, method string, path string, input any) (*http.Response, error) {
	var body *bytes.Reader
	if input == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(input)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return c.client.Do(req)
}

func responseError(method string, path string, resp *http.Response) error {
	var payload struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	if payload.Error.Message != "" {
		return fmt.Errorf("%s %s returned %s: %s: %s", method, path, resp.Status, payload.Error.Code, payload.Error.Message)
	}
	return fmt.Errorf("%s %s returned %s", method, path, resp.Status)
}

func decodeData(body io.Reader, output any) error {
	if output != nil {
		var payload struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.NewDecoder(body).Decode(&payload); err != nil {
			return err
		}
		if err := json.Unmarshal(payload.Data, output); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) ProjectAction(ctx context.Context, id int64, action entity.ProjectAction) (entity.Project, error) {
	path := fmt.Sprintf("/api/v1/projects/%d/operations", id)
	resp, err := c.do(ctx, http.MethodPost, path, action)
	if err != nil {
		return entity.Project{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusConflict || resp.StatusCode == http.StatusNotFound {
		return entity.Project{}, entity.ErrProjectTransition
	}
	if resp.StatusCode != http.StatusOK {
		return entity.Project{}, responseError(http.MethodPost, path, resp)
	}
	var project entity.Project
	err = decodeData(resp.Body, &project)
	return project, err
}

func (c *Client) MaxConcurrentAgents(ctx context.Context) (int, error) {
	var view entity.SettingsView
	if err := c.request(ctx, http.MethodGet, "/api/v1/settings", nil, &view); err != nil {
		return 0, err
	}
	var limit int
	if json.Unmarshal(view.Effective["max_concurrent_agents"], &limit) != nil || limit <= 0 {
		return 0, fmt.Errorf("invalid concurrency")
	}
	return limit, nil
}

func (c *Client) ManagedRoot(ctx context.Context) (string, error) {
	var settings struct {
		Effective struct {
			Root string `json:"managed_root"`
		} `json:"effective"`
	}
	err := c.request(ctx, http.MethodGet, "/api/v1/settings", nil, &settings)
	if err != nil {
		return "", err
	}
	if settings.Effective.Root == "" {
		return "", fmt.Errorf("missing managed_root setting")
	}
	return settings.Effective.Root, nil
}

func (c *Client) ProjectSettings(ctx context.Context, id int64) (entity.SettingsView, error) {
	var view entity.SettingsView
	err := c.request(ctx, http.MethodGet, fmt.Sprintf("/api/v1/projects/%d/settings", id), nil, &view)
	return view, err
}

func (c *Client) DeletedIssueIDs(ctx context.Context, ids []int64) ([]int64, error) {
	var deleted []int64
	err := c.request(ctx, http.MethodPost, "/api/v1/issues/deleted", map[string][]int64{"ids": ids}, &deleted)
	return deleted, err
}
