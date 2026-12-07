package memoid

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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
		c.baseURL = strings.TrimRight(baseURL, "/")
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

// APIError is returned for any non-2xx response. Use errors.As to read it.
// Kind, Used, Limit, Plan and ResetsAt are set when StatusCode is 402 (quota used up).
type APIError struct {
	StatusCode int
	Message    string
	Kind       string
	Used       int64
	Limit      int64
	Plan       string
	ResetsAt   time.Time
}

func (e *APIError) Error() string {
	return fmt.Sprintf("memoid: HTTP %d: %s", e.StatusCode, e.Message)
}

func parseAPIError(status int, body []byte) *APIError {
	e := &APIError{StatusCode: status}
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) == nil {
		_ = json.Unmarshal(fields["message"], &e.Message)
		_ = json.Unmarshal(fields["kind"], &e.Kind)
		_ = json.Unmarshal(fields["used"], &e.Used)
		_ = json.Unmarshal(fields["limit"], &e.Limit)
		_ = json.Unmarshal(fields["plan"], &e.Plan)
		_ = json.Unmarshal(fields["resets_at"], &e.ResetsAt)
	}
	if e.Message == "" {
		e.Message = strings.TrimSpace(string(body))
	}
	if e.Message == "" {
		e.Message = http.StatusText(status)
	}
	return e
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, body, out interface{}) error {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("memoid: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	reqURL := c.baseURL + path
	if len(query) > 0 {
		reqURL += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return fmt.Errorf("memoid: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("memoid: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("memoid: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, respBody)
	}

	if out == nil || len(bytes.TrimSpace(respBody)) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("memoid: decode response: %w", err)
	}
	return nil
}

func notFound(what string) error {
	return &APIError{StatusCode: http.StatusNotFound, Message: what + " not found"}
}

func esc(s string) string {
	return url.PathEscape(s)
}

// Add stores memories extracted from messages. WithUserID is required by the API.
func (c *Client) Add(ctx context.Context, messages []Message, opts ...AddOption) ([]AddResult, error) {
	req := &AddRequest{Messages: messages}
	for _, opt := range opts {
		opt(req)
	}
	var resp AddResponse
	if err := c.do(ctx, http.MethodPost, "/v1/memories", nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

func (c *Client) Get(ctx context.Context, memoryID string) (*Memory, error) {
	var m *Memory
	if err := c.do(ctx, http.MethodGet, "/v1/memories/"+esc(memoryID), nil, nil, &m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, notFound("memory")
	}
	return m, nil
}

// GetAll lists up to 100 memories, newest first. At least one of user, agent, run or project ID is required.
func (c *Client) GetAll(ctx context.Context, opts ...GetAllOption) ([]Memory, error) {
	query := url.Values{}
	for _, opt := range opts {
		opt(query)
	}
	var resp GetAllResponse
	if err := c.do(ctx, http.MethodGet, "/v1/memories", query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// Search finds memories by meaning. SearchWithUserID is required by the API.
func (c *Client) Search(ctx context.Context, query string, opts ...SearchOption) ([]SearchResult, error) {
	req := &SearchRequest{Query: query, Limit: 10}
	for _, opt := range opts {
		opt(req)
	}
	var resp SearchResponse
	if err := c.do(ctx, http.MethodPost, "/v1/search", nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// Recall searches a user's memories and, with RecallWithGraph(true), returns linked graph entities and relationships.
func (c *Client) Recall(ctx context.Context, query, userID string, opts ...RecallOption) (*RecallResult, error) {
	req := &RecallRequest{Query: query, UserID: userID}
	for _, opt := range opts {
		opt(req)
	}
	var resp RecallResult
	if err := c.do(ctx, http.MethodPost, "/v1/recall", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetUserContext returns a user's memories plus the org-wide graph entities and relationships.
func (c *Client) GetUserContext(ctx context.Context, userID string, opts ...ContextOption) (*UserContext, error) {
	query := url.Values{}
	query.Set("user_id", userID)
	for _, opt := range opts {
		opt(query)
	}
	var resp UserContext
	if err := c.do(ctx, http.MethodGet, "/v1/context", query, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Update replaces a memory's text. The API currently ignores metadata.
func (c *Client) Update(ctx context.Context, memoryID, memory string, metadata map[string]interface{}) (*Memory, error) {
	req := &UpdateRequest{Text: memory, Metadata: metadata}
	var m *Memory
	if err := c.do(ctx, http.MethodPut, "/v1/memories/"+esc(memoryID), nil, req, &m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, notFound("memory")
	}
	return m, nil
}

func (c *Client) Delete(ctx context.Context, memoryID string) error {
	return c.do(ctx, http.MethodDelete, "/v1/memories/"+esc(memoryID), nil, nil, nil)
}

// DeleteAll deletes every memory that matches the filters. At least one filter is required.
func (c *Client) DeleteAll(ctx context.Context, opts ...DeleteAllOption) error {
	query := url.Values{}
	for _, opt := range opts {
		opt(query)
	}
	return c.do(ctx, http.MethodDelete, "/v1/memories", query, nil, nil)
}

func (c *Client) History(ctx context.Context, memoryID string) ([]MemoryHistory, error) {
	var history []MemoryHistory
	if err := c.do(ctx, http.MethodGet, "/v1/memories/"+esc(memoryID)+"/history", nil, nil, &history); err != nil {
		return nil, err
	}
	return history, nil
}

// BatchUpdate replaces the text of several memories. The API currently ignores metadata.
func (c *Client) BatchUpdate(ctx context.Context, memories []BatchUpdateItem) error {
	return c.do(ctx, http.MethodPut, "/v1/batch", nil, &BatchUpdateRequest{Memories: memories}, nil)
}

func (c *Client) BatchDelete(ctx context.Context, memoryIDs []string) error {
	type item struct {
		MemoryID string `json:"memory_id"`
	}
	req := struct {
		Memories []item `json:"memories"`
	}{Memories: make([]item, len(memoryIDs))}
	for i, id := range memoryIDs {
		req.Memories[i] = item{MemoryID: id}
	}
	return c.do(ctx, http.MethodDelete, "/v1/batch", nil, req, nil)
}

func (c *Client) Feedback(ctx context.Context, memoryID, feedback, reason string) error {
	req := struct {
		MemoryID       string `json:"memory_id"`
		Feedback       string `json:"feedback"`
		FeedbackReason string `json:"feedback_reason,omitempty"`
	}{memoryID, feedback, reason}
	return c.do(ctx, http.MethodPost, "/v1/feedback", nil, req, nil)
}

// GetUsers lists the user IDs that have memories in this org.
func (c *Client) GetUsers(ctx context.Context) ([]string, error) {
	var resp struct {
		Results []struct {
			Type string `json:"type"`
			Name string `json:"name"`
		} `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1/entities", nil, nil, &resp); err != nil {
		return nil, err
	}
	users := make([]string, 0, len(resp.Results))
	for _, r := range resp.Results {
		users = append(users, r.Name)
	}
	return users, nil
}

// DeleteUser deletes all memories for a user.
func (c *Client) DeleteUser(ctx context.Context, userID string) error {
	return c.do(ctx, http.MethodDelete, "/v1/entities/user/"+esc(userID), nil, nil, nil)
}

func (c *Client) GetProjects(ctx context.Context) ([]Project, error) {
	var projects []Project
	if err := c.do(ctx, http.MethodGet, "/v1/projects", nil, nil, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (c *Client) GetProject(ctx context.Context, projectID string) (*Project, error) {
	var p *Project
	if err := c.do(ctx, http.MethodGet, "/v1/projects/"+esc(projectID), nil, nil, &p); err != nil {
		return nil, err
	}
	if p == nil {
		return nil, notFound("project")
	}
	return p, nil
}

// CreateProject creates a project. If instructions or categories are set, it then updates the
// project with them. If that update fails, the created project is returned along with the error.
func (c *Client) CreateProject(ctx context.Context, name string, opts ...ProjectOption) (*Project, error) {
	req := &ProjectCreateRequest{Name: name}
	for _, opt := range opts {
		opt(req)
	}
	body := struct {
		Name string `json:"name"`
	}{req.Name}
	var p Project
	if err := c.do(ctx, http.MethodPost, "/v1/projects", nil, body, &p); err != nil {
		return nil, err
	}
	if req.CustomInstructions == nil && req.CustomCategories == nil {
		return &p, nil
	}
	update := &ProjectUpdateRequest{CustomInstructions: req.CustomInstructions}
	if req.CustomCategories != nil {
		update.CustomCategories = &req.CustomCategories
	}
	updated, err := c.patchProject(ctx, p.ID, update)
	if err != nil {
		return &p, err
	}
	return updated, nil
}

// UpdateProject changes only the fields you pass. Custom instructions can be at most 4,000 characters.
func (c *Client) UpdateProject(ctx context.Context, projectID string, opts ...ProjectUpdateOptionFn) (*Project, error) {
	req := &ProjectUpdateRequest{}
	for _, opt := range opts {
		opt(req)
	}
	return c.patchProject(ctx, projectID, req)
}

func (c *Client) patchProject(ctx context.Context, projectID string, req *ProjectUpdateRequest) (*Project, error) {
	var p *Project
	if err := c.do(ctx, http.MethodPatch, "/v1/projects/"+esc(projectID), nil, req, &p); err != nil {
		return nil, err
	}
	if p == nil {
		return nil, notFound("project")
	}
	return p, nil
}

func (c *Client) DeleteProject(ctx context.Context, projectID string) error {
	return c.do(ctx, http.MethodDelete, "/v1/projects/"+esc(projectID), nil, nil, nil)
}

func (c *Client) AddGraphEntity(ctx context.Context, req AddEntityRequest) (*GraphEntity, error) {
	var e GraphEntity
	if err := c.do(ctx, http.MethodPost, "/v1/graph/entities", nil, req, &e); err != nil {
		return nil, err
	}
	return &e, nil
}

// GetGraphEntities lists graph entities. A limit of 0 uses the API default of 100.
func (c *Client) GetGraphEntities(ctx context.Context, limit int) ([]GraphEntity, error) {
	var resp struct {
		Results []GraphEntity `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1/graph/entities", limitQuery(limit), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// GetGraphEntity returns an entity with its relationships and connected entities.
func (c *Client) GetGraphEntity(ctx context.Context, name string) (*GraphEntityContext, error) {
	var resp GraphEntityContext
	if err := c.do(ctx, http.MethodGet, "/v1/graph/entities/"+esc(name), nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) DeleteGraphEntity(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, "/v1/graph/entities/"+esc(name), nil, nil, nil)
}

// AddGraphRelationship links two entities. Empty subject or object types default to "entity".
func (c *Client) AddGraphRelationship(ctx context.Context, req AddRelationshipRequest) error {
	return c.do(ctx, http.MethodPost, "/v1/graph/relationships", nil, req, nil)
}

// GetGraphRelationships lists relationships. A limit of 0 uses the API default of 100.
func (c *Client) GetGraphRelationships(ctx context.Context, limit int) ([]GraphRelationship, error) {
	var resp struct {
		Results []GraphRelationship `json:"results"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1/graph/relationships", limitQuery(limit), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

func (c *Client) DeleteGraphRelationship(ctx context.Context, subject, predicate, object string) error {
	query := url.Values{}
	query.Set("subject", subject)
	query.Set("predicate", predicate)
	query.Set("object", object)
	return c.do(ctx, http.MethodDelete, "/v1/graph/relationships", query, nil, nil)
}

// QueryGraph returns entities related to entity. A depth of 0 uses the API default of 2.
func (c *Client) QueryGraph(ctx context.Context, entity string, depth int) ([]GraphEntity, error) {
	req := struct {
		Entity string `json:"entity"`
		Depth  int    `json:"depth,omitempty"`
	}{entity, depth}
	var resp struct {
		Results []GraphEntity `json:"results"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1/graph/query", nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// SearchGraph finds entities that match query. A limit of 0 uses the API default of 20.
func (c *Client) SearchGraph(ctx context.Context, query string, limit int) ([]GraphEntity, error) {
	req := struct {
		Query string `json:"query"`
		Limit int    `json:"limit,omitempty"`
	}{query, limit}
	var resp struct {
		Results []GraphEntity `json:"results"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1/graph/search", nil, req, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// ExtractKnowledge pulls entities and relationships out of text and stores them in the graph.
func (c *Client) ExtractKnowledge(ctx context.Context, req ExtractRequest) (*ExtractResult, error) {
	var resp ExtractResult
	if err := c.do(ctx, http.MethodPost, "/v1/graph/extract", nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func limitQuery(limit int) url.Values {
	if limit <= 0 {
		return nil
	}
	return url.Values{"limit": {strconv.Itoa(limit)}}
}

// GetUsageStats returns usage for the last 30 days plus the org's plan limits.
func (c *Client) GetUsageStats(ctx context.Context) (*UsageStats, error) {
	var stats UsageStats
	if err := c.do(ctx, http.MethodGet, "/v1/usage/stats", nil, nil, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

// GetUsageDaily returns API calls per day. The API always returns the last 30 days and ignores days.
func (c *Client) GetUsageDaily(ctx context.Context, days int) ([]DailyUsage, error) {
	var query url.Values
	if days > 0 {
		query = url.Values{"days": {strconv.Itoa(days)}}
	}
	var resp struct {
		Usage []DailyUsage `json:"usage"`
		Days  int          `json:"days"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1/usage/daily", query, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Usage, nil
}
