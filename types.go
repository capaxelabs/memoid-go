package memoid

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Memory struct {
	ID        string                 `json:"id"`
	Memory    string                 `json:"memory"`
	Hash      string                 `json:"hash,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	AgentID   string                 `json:"agent_id,omitempty"`
	RunID     string                 `json:"run_id,omitempty"`
	ProjectID string                 `json:"project_id,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	EventDate string                 `json:"event_date,omitempty"`
	CreatedAt *time.Time             `json:"created_at,omitempty"`
	UpdatedAt *time.Time             `json:"updated_at,omitempty"`
}

const (
	EventAdd    = "ADD"
	EventUpdate = "UPDATE"
	EventDelete = "DELETE"
	EventNone   = "NONE"
)

type AddResult struct {
	ID             string         `json:"id"`
	Memory         string         `json:"memory"`
	Event          string         `json:"event"`
	PreviousMemory string         `json:"previous_memory,omitempty"`
	GraphData      *ExtractResult `json:"graph_data,omitempty"`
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
	EventDate string                 `json:"event_date,omitempty"`
	CreatedAt *time.Time             `json:"created_at,omitempty"`
	UpdatedAt *time.Time             `json:"updated_at,omitempty"`
}

type MemoryHistory struct {
	ID         string     `json:"id"`
	MemoryID   string     `json:"memory_id"`
	ProjectID  string     `json:"project_id,omitempty"`
	Event      string     `json:"event"`
	PrevMemory string     `json:"prev_memory,omitempty"`
	NewMemory  string     `json:"new_memory"`
	CreatedAt  *time.Time `json:"created_at,omitempty"`
}

type RecallResult struct {
	Memories      []SearchResult      `json:"memories"`
	Entities      []GraphEntity       `json:"entities,omitempty"`
	Relationships []GraphRelationship `json:"relationships,omitempty"`
}

type UserContext struct {
	Memories      []Memory            `json:"memories"`
	Entities      []GraphEntity       `json:"entities"`
	Relationships []GraphRelationship `json:"relationships"`
	Stats         ContextStats        `json:"stats"`
}

type ContextStats struct {
	TotalMemories      int `json:"total_memories"`
	TotalEntities      int `json:"total_entities"`
	TotalRelationships int `json:"total_relationships"`
}

// Project.CustomCategories is sent by the API as a comma-separated string.
// UnmarshalJSON splits it into a list.
type Project struct {
	ID                 string     `json:"id"`
	OrgID              string     `json:"org_id,omitempty"`
	Name               string     `json:"name"`
	CustomInstructions string     `json:"custom_instructions,omitempty"`
	CustomCategories   []string   `json:"custom_categories"`
	SearchThreshold    float64    `json:"search_threshold,omitempty"`
	CreatedAt          *time.Time `json:"created_at,omitempty"`
	UpdatedAt          *time.Time `json:"updated_at,omitempty"`
}

func (p *Project) UnmarshalJSON(data []byte) error {
	type alias Project
	aux := struct {
		*alias
		CustomCategories json.RawMessage `json:"custom_categories"`
	}{alias: (*alias)(p)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	p.CustomCategories = []string{}
	raw := bytes.TrimSpace(aux.CustomCategories)
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if raw[0] == '[' {
		var list []string
		if err := json.Unmarshal(raw, &list); err != nil {
			return err
		}
		p.CustomCategories = append(p.CustomCategories, list...)
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	for _, c := range strings.Split(s, ",") {
		if c = strings.TrimSpace(c); c != "" {
			p.CustomCategories = append(p.CustomCategories, c)
		}
	}
	return nil
}

type GraphEntity struct {
	UID          string   `json:"uid,omitempty"`
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	OrgID        string   `json:"org_id,omitempty"`
	UserID       string   `json:"user_id,omitempty"`
	MemoryIDs    []string `json:"memory_ids,omitempty"`
	MentionCount int      `json:"mention_count,omitempty"`
}

type GraphRelationship struct {
	Subject   string  `json:"subject"`
	Predicate string  `json:"predicate"`
	Object    string  `json:"object"`
	MemoryID  string  `json:"memory_id,omitempty"`
	Strength  float64 `json:"strength,omitempty"`
}

type GraphEntityContext struct {
	Entity        *GraphEntity        `json:"entity,omitempty"`
	Relationships []GraphRelationship `json:"relationships"`
	Connected     []GraphEntity       `json:"connected"`
}

type ExtractResult struct {
	Entities      []GraphEntity       `json:"entities"`
	Relationships []GraphRelationship `json:"relationships"`
}

type UsageStats struct {
	Stats  UsageSummary `json:"stats"`
	Period UsagePeriod  `json:"period"`
	Limits UsageLimits  `json:"limits"`
}

type UsageSummary struct {
	TotalAPICalls   int64           `json:"total_api_calls"`
	SuccessfulCalls int64           `json:"successful_calls"`
	FailedCalls     int64           `json:"failed_calls"`
	AvgLatencyMs    float64         `json:"avg_latency_ms"`
	TotalMemories   int64           `json:"total_memories"`
	TopEndpoints    []EndpointUsage `json:"top_endpoints"`
}

type EndpointUsage struct {
	Endpoint string `json:"endpoint"`
	Count    int64  `json:"count"`
}

type UsagePeriod struct {
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	Days int       `json:"days"`
}

type UsageLimits struct {
	Tier               string `json:"tier"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
	MaxMemories        int    `json:"max_memories"`
	EmbeddingDimension int    `json:"embedding_dimension"`
}

type DailyUsage struct {
	Date  string `json:"date"`
	Calls int64  `json:"calls"`
}

type AddRequest struct {
	Messages           []Message              `json:"messages"`
	UserID             string                 `json:"user_id,omitempty"`
	AgentID            string                 `json:"agent_id,omitempty"`
	RunID              string                 `json:"run_id,omitempty"`
	ProjectID          string                 `json:"project_id,omitempty"`
	Metadata           map[string]interface{} `json:"metadata,omitempty"`
	Infer              *bool                  `json:"infer,omitempty"`
	ExtractGraph       *bool                  `json:"extract_graph,omitempty"`
	Instructions       string                 `json:"instructions,omitempty"`
	UpdateInstructions string                 `json:"update_instructions,omitempty"`
}

type AddResponse struct {
	Results []AddResult `json:"results"`
}

type GetAllResponse struct {
	Results []Memory `json:"results"`
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
}

type SearchRequest struct {
	Query     string                 `json:"query"`
	UserID    string                 `json:"user_id,omitempty"`
	AgentID   string                 `json:"agent_id,omitempty"`
	RunID     string                 `json:"run_id,omitempty"`
	ProjectID string                 `json:"project_id,omitempty"`
	Limit     int                    `json:"limit,omitempty"`
	Threshold float64                `json:"threshold,omitempty"`
	Filters   map[string]interface{} `json:"filters,omitempty"`
}

type RecallRequest struct {
	Query        string  `json:"query"`
	UserID       string  `json:"user_id"`
	AgentID      string  `json:"agent_id,omitempty"`
	RunID        string  `json:"run_id,omitempty"`
	ProjectID    string  `json:"project_id,omitempty"`
	MemoryLimit  int     `json:"memory_limit,omitempty"`
	Threshold    float64 `json:"threshold,omitempty"`
	IncludeGraph bool    `json:"include_graph"`
}

type UpdateRequest struct {
	Text     string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// BatchUpdateItem is sent as {"memory_id", "text", "metadata"}.
type BatchUpdateItem struct {
	ID       string                 `json:"memory_id"`
	Memory   string                 `json:"text"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

type BatchUpdateRequest struct {
	Memories []BatchUpdateItem `json:"memories"`
}

type ProjectCreateRequest struct {
	Name               string
	CustomInstructions *string
	CustomCategories   []string
}

type ProjectUpdateRequest struct {
	Name               *string   `json:"name,omitempty"`
	CustomInstructions *string   `json:"custom_instructions,omitempty"`
	CustomCategories   *[]string `json:"custom_categories,omitempty"`
}

type AddEntityRequest struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	UserID string `json:"user_id,omitempty"`
}

type AddRelationshipRequest struct {
	Subject     string `json:"subject"`
	SubjectType string `json:"subject_type,omitempty"`
	Predicate   string `json:"predicate"`
	Object      string `json:"object"`
	ObjectType  string `json:"object_type,omitempty"`
	MemoryID    string `json:"memory_id,omitempty"`
}

type ExtractRequest struct {
	Text     string `json:"text"`
	MemoryID string `json:"memory_id,omitempty"`
	UserID   string `json:"user_id,omitempty"`
}
