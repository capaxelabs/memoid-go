package memoid

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

type ClientOption func(*Client)

func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		apiKey:  apiKey,
		baseURL: "https://api.memoid.dev",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, query url.Values) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	reqURL := c.baseURL + path
	if query != nil && len(query) > 0 {
		reqURL += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

func (c *Client) Add(ctx context.Context, messages []Message, opts ...AddOption) ([]Memory, error) {
	req := &AddRequest{Messages: messages}
	for _, opt := range opts {
		opt(req)
	}

	body, err := c.doRequest(ctx, http.MethodPost, "/v1/memories", req, nil)
	if err != nil {
		return nil, err
	}

	var resp AddResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.Memories, nil
}

func (c *Client) Get(ctx context.Context, memoryID string) (*Memory, error) {
	body, err := c.doRequest(ctx, http.MethodGet, "/v1/memories/"+memoryID, nil, nil)
	if err != nil {
		return nil, err
	}

	var memory Memory
	if err := json.Unmarshal(body, &memory); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &memory, nil
}

func (c *Client) GetAll(ctx context.Context, opts ...GetAllOption) ([]Memory, error) {
	query := url.Values{}
	for _, opt := range opts {
		opt(query)
	}

	body, err := c.doRequest(ctx, http.MethodGet, "/v1/memories", nil, query)
	if err != nil {
		return nil, err
	}

	var resp GetAllResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.Memories, nil
}

func (c *Client) Search(ctx context.Context, query string, opts ...SearchOption) ([]SearchResult, error) {
	req := &SearchRequest{Query: query, Limit: 10}
	for _, opt := range opts {
		opt(req)
	}

	body, err := c.doRequest(ctx, http.MethodPost, "/v1/search", req, nil)
	if err != nil {
		return nil, err
	}

	var resp SearchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.Results, nil
}

func (c *Client) Update(ctx context.Context, memoryID, memory string, metadata map[string]interface{}) (*Memory, error) {
	req := &UpdateRequest{Memory: memory, Metadata: metadata}

	body, err := c.doRequest(ctx, http.MethodPut, "/v1/memories/"+memoryID, req, nil)
	if err != nil {
		return nil, err
	}

	var m Memory
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &m, nil
}

func (c *Client) Delete(ctx context.Context, memoryID string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/v1/memories/"+memoryID, nil, nil)
	return err
}

func (c *Client) DeleteAll(ctx context.Context, opts ...DeleteAllOption) error {
	query := url.Values{}
	for _, opt := range opts {
		opt(query)
	}

	_, err := c.doRequest(ctx, http.MethodDelete, "/v1/memories", nil, query)
	return err
}

func (c *Client) History(ctx context.Context, memoryID string) ([]MemoryHistory, error) {
	body, err := c.doRequest(ctx, http.MethodGet, "/v1/memories/"+memoryID+"/history", nil, nil)
	if err != nil {
		return nil, err
	}

	var resp HistoryResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.History, nil
}

func (c *Client) BatchUpdate(ctx context.Context, memories []BatchUpdateItem) ([]Memory, error) {
	req := &BatchUpdateRequest{Memories: memories}

	body, err := c.doRequest(ctx, http.MethodPut, "/v1/batch", req, nil)
	if err != nil {
		return nil, err
	}

	var resp BatchUpdateResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.Memories, nil
}

func (c *Client) BatchDelete(ctx context.Context, opts ...BatchDeleteOption) error {
	req := &BatchDeleteRequest{}
	for _, opt := range opts {
		opt(req)
	}

	_, err := c.doRequest(ctx, http.MethodDelete, "/v1/batch", req, nil)
	return err
}

func (c *Client) GetProjects(ctx context.Context) ([]Project, error) {
	body, err := c.doRequest(ctx, http.MethodGet, "/v1/projects", nil, nil)
	if err != nil {
		return nil, err
	}

	var resp ProjectsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.Projects, nil
}

func (c *Client) CreateProject(ctx context.Context, name string, opts ...ProjectOption) (*Project, error) {
	req := &ProjectCreateRequest{Name: name}
	for _, opt := range opts {
		opt(req)
	}

	body, err := c.doRequest(ctx, http.MethodPost, "/v1/projects", req, nil)
	if err != nil {
		return nil, err
	}

	var p Project
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &p, nil
}

func (c *Client) UpdateProject(ctx context.Context, projectID string, opts ...ProjectUpdateOptionFn) (*Project, error) {
	req := &ProjectUpdateRequest{}
	for _, opt := range opts {
		opt(req)
	}

	body, err := c.doRequest(ctx, http.MethodPut, "/v1/projects/"+projectID, req, nil)
	if err != nil {
		return nil, err
	}

	var p Project
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &p, nil
}

func (c *Client) DeleteProject(ctx context.Context, projectID string) error {
	_, err := c.doRequest(ctx, http.MethodDelete, "/v1/projects/"+projectID, nil, nil)
	return err
}

func (c *Client) GetEntities(ctx context.Context, opts ...GraphOption) (*Graph, error) {
	return c.GetGraph(ctx, opts...)
}

func (c *Client) GetGraph(ctx context.Context, opts ...GraphOption) (*Graph, error) {
	query := url.Values{}
	for _, opt := range opts {
		opt(query)
	}

	body, err := c.doRequest(ctx, http.MethodGet, "/v1/graph", nil, query)
	if err != nil {
		return nil, err
	}

	var graph Graph
	if err := json.Unmarshal(body, &graph); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &graph, nil
}

func (c *Client) GetUsageStats(ctx context.Context) (*UsageStats, error) {
	body, err := c.doRequest(ctx, http.MethodGet, "/v1/usage/stats", nil, nil)
	if err != nil {
		return nil, err
	}

	var stats UsageStats
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &stats, nil
}

func (c *Client) GetUsageDaily(ctx context.Context, days int) ([]DailyUsage, error) {
	if days <= 0 {
		days = 30
	}

	query := url.Values{}
	query.Set("days", fmt.Sprintf("%d", days))

	body, err := c.doRequest(ctx, http.MethodGet, "/v1/usage/daily", nil, query)
	if err != nil {
		return nil, err
	}

	var resp DailyUsageResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return resp.Daily, nil
}
