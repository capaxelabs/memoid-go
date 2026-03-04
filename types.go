package memoid

import "time"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Memory struct {
	ID        string                 `json:"id"`
	Memory    string                 `json:"memory"`
	UserID    string                 `json:"user_id,omitempty"`
	AgentID   string                 `json:"agent_id,omitempty"`
	RunID     string                 `json:"run_id,omitempty"`
	ProjectID string                 `json:"project_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt *time.Time             `json:"created_at,omitempty"`
	UpdatedAt *time.Time             `json:"updated_at,omitempty"`
}

type SearchResult struct {
	ID        string                 `json:"id"`
	Memory    string                 `json:"memory"`
	Score     float64                `json:"score"`
	UserID    string                 `json:"user_id,omitempty"`
	AgentID   string                 `json:"agent_id,omitempty"`
	RunID     string                 `json:"run_id,omitempty"`
	ProjectID string                 `json:"project_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

type MemoryHistory struct {
	ID         string     `json:"id"`
	MemoryID   string     `json:"memory_id"`
	Event      string     `json:"event"`
	PrevMemory string     `json:"prev_memory,omitempty"`
	NewMemory  string     `json:"new_memory,omitempty"`
	CreatedAt  *time.Time `json:"created_at,omitempty"`
}

type Project struct {
	ID                 string     `json:"id"`
	Name               string     `json:"name"`
	CustomInstructions string     `json:"custom_instructions,omitempty"`
	CustomCategories   []string   `json:"custom_categories,omitempty"`
	SearchThreshold    float64    `json:"search_threshold,omitempty"`
	CreatedAt          *time.Time `json:"created_at,omitempty"`
	UpdatedAt          *time.Time `json:"updated_at,omitempty"`
}

type UsageStats struct {
	TotalMemories  int     `json:"total_memories"`
	TotalSearches  int     `json:"total_searches"`
	TotalAPICalls  int     `json:"total_api_calls"`
	AvgLatencyMs   float64 `json:"avg_latency_ms"`
}

type DailyUsage struct {
	Date          string  `json:"date"`
	APICalls      int     `json:"api_calls"`
	MemoriesAdded int     `json:"memories_added"`
	Searches      int     `json:"searches"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
}

type GraphEntity struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Type     string                 `json:"type"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type GraphRelation struct {
	Source   string                 `json:"source"`
	Target   string                 `json:"target"`
	Relation string                 `json:"relation"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type Graph struct {
	Entities  []GraphEntity  `json:"entities"`
	Relations []GraphRelation `json:"relations"`
}

// Request / response types

type AddRequest struct {
	Messages     []Message              `json:"messages"`
	UserID       string                 `json:"user_id,omitempty"`
	AgentID      string                 `json:"agent_id,omitempty"`
	RunID        string                 `json:"run_id,omitempty"`
	ProjectID    string                 `json:"project_id,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	Infer        bool                   `json:"infer,omitempty"`
	ExtractGraph bool                   `json:"extract_graph,omitempty"`
}

type AddResponse struct {
	Memories []Memory `json:"memories"`
}

type SearchRequest struct {
	Query     string  `json:"query"`
	UserID    string  `json:"user_id,omitempty"`
	AgentID   string  `json:"agent_id,omitempty"`
	RunID     string  `json:"run_id,omitempty"`
	ProjectID string  `json:"project_id,omitempty"`
	Limit     int     `json:"limit,omitempty"`
	Threshold float64 `json:"threshold,omitempty"`
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

type GetAllResponse struct {
	Memories []Memory `json:"memories"`
}

type UpdateRequest struct {
	Memory   string                 `json:"memory"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type BatchUpdateItem struct {
	ID       string                 `json:"id"`
	Memory   string                 `json:"memory"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type BatchUpdateRequest struct {
	Memories []BatchUpdateItem `json:"memories"`
}

type BatchUpdateResponse struct {
	Memories []Memory `json:"memories"`
}

type BatchDeleteRequest struct {
	MemoryIDs []string `json:"memory_ids,omitempty"`
	UserID    string   `json:"user_id,omitempty"`
	AgentID   string   `json:"agent_id,omitempty"`
}

type HistoryResponse struct {
	History []MemoryHistory `json:"history"`
}

type ProjectsResponse struct {
	Projects []Project `json:"projects"`
}

type ProjectCreateRequest struct {
	Name               string   `json:"name"`
	CustomInstructions string   `json:"custom_instructions,omitempty"`
	CustomCategories   []string `json:"custom_categories,omitempty"`
	SearchThreshold    float64  `json:"search_threshold,omitempty"`
}

type ProjectUpdateRequest struct {
	Name               string   `json:"name,omitempty"`
	CustomInstructions string   `json:"custom_instructions,omitempty"`
	CustomCategories   []string `json:"custom_categories,omitempty"`
	SearchThreshold    float64  `json:"search_threshold,omitempty"`
}

type DailyUsageResponse struct {
	Daily []DailyUsage `json:"daily"`
}
