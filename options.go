package memoid

import (
	"net/url"
	"strconv"
)

// Add options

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

func WithInfer(infer bool) AddOption {
	return func(r *AddRequest) { r.Infer = infer }
}

func WithExtractGraph(extract bool) AddOption {
	return func(r *AddRequest) { r.ExtractGraph = extract }
}

// GetAll options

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

func GetAllWithLimit(limit int) GetAllOption {
	return func(v url.Values) { v.Set("limit", strconv.Itoa(limit)) }
}

func GetAllWithOffset(offset int) GetAllOption {
	return func(v url.Values) { v.Set("offset", strconv.Itoa(offset)) }
}

// Search options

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

// DeleteAll options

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

// BatchDelete options

type BatchDeleteOption func(*BatchDeleteRequest)

func BatchDeleteWithMemoryIDs(ids []string) BatchDeleteOption {
	return func(r *BatchDeleteRequest) { r.MemoryIDs = ids }
}

func BatchDeleteWithUserID(userID string) BatchDeleteOption {
	return func(r *BatchDeleteRequest) { r.UserID = userID }
}

func BatchDeleteWithAgentID(agentID string) BatchDeleteOption {
	return func(r *BatchDeleteRequest) { r.AgentID = agentID }
}

// Graph options

type GraphOption func(url.Values)

func GraphWithUserID(userID string) GraphOption {
	return func(v url.Values) { v.Set("user_id", userID) }
}

func GraphWithAgentID(agentID string) GraphOption {
	return func(v url.Values) { v.Set("agent_id", agentID) }
}

// Project create options

type ProjectOption func(*ProjectCreateRequest)

func ProjectWithInstructions(instructions string) ProjectOption {
	return func(r *ProjectCreateRequest) { r.CustomInstructions = instructions }
}

func ProjectWithCategories(categories []string) ProjectOption {
	return func(r *ProjectCreateRequest) { r.CustomCategories = categories }
}

func ProjectWithSearchThreshold(threshold float64) ProjectOption {
	return func(r *ProjectCreateRequest) { r.SearchThreshold = threshold }
}

// Project update options

type ProjectUpdateOptionFn func(*ProjectUpdateRequest)

func UpdateProjectName(name string) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) { r.Name = name }
}

func UpdateProjectInstructions(instructions string) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) { r.CustomInstructions = instructions }
}

func UpdateProjectCategories(categories []string) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) { r.CustomCategories = categories }
}

func UpdateProjectSearchThreshold(threshold float64) ProjectUpdateOptionFn {
	return func(r *ProjectUpdateRequest) { r.SearchThreshold = threshold }
}
