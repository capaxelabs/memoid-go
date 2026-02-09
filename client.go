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
