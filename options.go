package memoid

import (
	"net/url"
	"strconv"
)

type AddOption func(*AddRequest)

func WithUserID(userID string) AddOption {
	return func(r *AddRequest) { r.UserID = userID }
}

func WithAgentID(agentID string) AddOption {
	return func(r *AddRequest) { r.AgentID = agentID }
}

func WithRunID(runID string) AddOption {
	return func(r *AddRequest) { r.RunID = runID }
}

func WithProjectID(projectID string) AddOption {
	return func(r *AddRequest) { r.ProjectID = projectID }
}

func WithMetadata(metadata map[string]interface{}) AddOption {
	return func(r *AddRequest) { r.Metadata = metadata }
}

// WithInfer(false) stores the messages as given instead of extracting facts. The API default is true.
func WithInfer(infer bool) AddOption {
	return func(r *AddRequest) { r.Infer = &infer }
}

func WithExtractGraph(extract bool) AddOption {
	return func(r *AddRequest) { r.ExtractGraph = &extract }
}

func WithInstructions(instructions string) AddOption {
	return func(r *AddRequest) { r.Instructions = instructions }
}

func WithUpdateInstructions(instructions string) AddOption {
	return func(r *AddRequest) { r.UpdateInstructions = instructions }
}

type GetAllOption func(url.Values)

func GetAllWithUserID(userID string) GetAllOption {
	return func(v url.Values) { v.Set("user_id", userID) }
}

func GetAllWithAgentID(agentID string) GetAllOption {
	return func(v url.Values) { v.Set("agent_id", agentID) }
}

func GetAllWithRunID(runID string) GetAllOption {
	return func(v url.Values) { v.Set("run_id", runID) }
}

func GetAllWithProjectID(projectID string) GetAllOption {
	return func(v url.Values) { v.Set("project_id", projectID) }
}

// Deprecated: the API ignores limit and returns at most 100 memories.
func GetAllWithLimit(limit int) GetAllOption {
	return func(v url.Values) { v.Set("limit", strconv.Itoa(limit)) }
}

// Deprecated: the API ignores offset and has no pagination.
func GetAllWithOffset(offset int) GetAllOption {
	return func(v url.Values) { v.Set("offset", strconv.Itoa(offset)) }
}

type SearchOption func(*SearchRequest)

func SearchWithUserID(userID string) SearchOption {
	return func(r *SearchRequest) { r.UserID = userID }
}

func SearchWithAgentID(agentID string) SearchOption {
	return func(r *SearchRequest) { r.AgentID = agentID }
}

func SearchWithRunID(runID string) SearchOption {
	return func(r *SearchRequest) { r.RunID = runID }
}

func SearchWithProjectID(projectID string) SearchOption {
	return func(r *SearchRequest) { r.ProjectID = projectID }
}

func SearchWithLimit(limit int) SearchOption {
	return func(r *SearchRequest) { r.Limit = limit }
}

func SearchWithThreshold(threshold float64) SearchOption {
	return func(r *SearchRequest) { r.Threshold = threshold }
}

// SearchWithFilters sends filters with the search. The API accepts them but does not apply them yet.
func SearchWithFilters(filters map[string]interface{}) SearchOption {
	return func(r *SearchRequest) { r.Filters = filters }
}

type RecallOption func(*RecallRequest)

func RecallWithAgentID(agentID string) RecallOption {
	return func(r *RecallRequest) { r.AgentID = agentID }
}

func RecallWithRunID(runID string) RecallOption {
	return func(r *RecallRequest) { r.RunID = runID }
}

func RecallWithProjectID(projectID string) RecallOption {
	return func(r *RecallRequest) { r.ProjectID = projectID }
}

// RecallWithMemoryLimit caps returned memories. The API default is 5.
func RecallWithMemoryLimit(limit int) RecallOption {
	return func(r *RecallRequest) { r.MemoryLimit = limit }
}

// RecallWithThreshold sets the minimum score. The API default is 0.3.
func RecallWithThreshold(threshold float64) RecallOption {
	return func(r *RecallRequest) { r.Threshold = threshold }
}

func RecallWithGraph(include bool) RecallOption {
	return func(r *RecallRequest) { r.IncludeGraph = include }
}

type ContextOption func(url.Values)

func ContextWithAgentID(agentID string) ContextOption {
	return func(v url.Values) { v.Set("agent_id", agentID) }
}

// ContextWithLimit caps memories and graph items. The API default is 500.
func ContextWithLimit(limit int) ContextOption {
	return func(v url.Values) { v.Set("limit", strconv.Itoa(limit)) }
}

type DeleteAllOption func(url.Values)

func DeleteAllWithUserID(userID string) DeleteAllOption {
	return func(v url.Values) { v.Set("user_id", userID) }
}

func DeleteAllWithAgentID(agentID string) DeleteAllOption {
	return func(v url.Values) { v.Set("agent_id", agentID) }
}

func DeleteAllWithRunID(runID string) DeleteAllOption {
	return func(v url.Values) { v.Set("run_id", runID) }
}

func DeleteAllWithProjectID(projectID string) DeleteAllOption {
	return func(v url.Values) { v.Set("project_id", projectID) }
}

type ProjectOption func(*ProjectCreateRequest)

func ProjectWithInstructions(instructions string) ProjectOption {
	return func(r *ProjectCreateRequest) { r.CustomInstructions = &instructions }
}

func ProjectWithCategories(categories []string) ProjectOption {
	return func(r *ProjectCreateRequest) { r.CustomCategories = categories }
}

type ProjectUpdateOptionFn func(*ProjectUpdateRequest)

func UpdateProjectName(name string) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) { r.Name = &name }
}

// UpdateProjectInstructions sets instructions. Pass "" to clear them.
func UpdateProjectInstructions(instructions string) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) { r.CustomInstructions = &instructions }
}

// UpdateProjectCategories sets categories. Pass an empty slice to clear them.
func UpdateProjectCategories(categories []string) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) {
		if categories == nil {
			categories = []string{}
		}
		r.CustomCategories = &categories
	}
}
