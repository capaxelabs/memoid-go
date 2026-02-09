package memoid

import (
	"net/url"
	"strconv"
)

type AddOption func(*AddRequest)

func WithUserID(userID string) AddOption {
	return func(r *AddRequest) {
		r.UserID = userID
	}
}

func WithAgentID(agentID string) AddOption {
	return func(r *AddRequest) {
		r.AgentID = agentID
	}
}

func WithMetadata(metadata map[string]interface{}) AddOption {
	return func(r *AddRequest) {
		r.Metadata = metadata
	}
}

type GetAllOption func(url.Values)

func GetAllWithUserID(userID string) GetAllOption {
	return func(v url.Values) {
		v.Set("user_id", userID)
	}
}

func GetAllWithAgentID(agentID string) GetAllOption {
	return func(v url.Values) {
		v.Set("agent_id", agentID)
	}
}

func GetAllWithLimit(limit int) GetAllOption {
	return func(v url.Values) {
		v.Set("limit", strconv.Itoa(limit))
	}
}

func GetAllWithOffset(offset int) GetAllOption {
	return func(v url.Values) {
		v.Set("offset", strconv.Itoa(offset))
	}
}

type SearchOption func(*SearchRequest)

func SearchWithUserID(userID string) SearchOption {
	return func(r *SearchRequest) {
		r.UserID = userID
	}
}

func SearchWithAgentID(agentID string) SearchOption {
	return func(r *SearchRequest) {
		r.AgentID = agentID
	}
}

func SearchWithLimit(limit int) SearchOption {
	return func(r *SearchRequest) {
		r.Limit = limit
	}
}

type DeleteAllOption func(url.Values)

func DeleteAllWithUserID(userID string) DeleteAllOption {
	return func(v url.Values) {
		v.Set("user_id", userID)
	}
}

func DeleteAllWithAgentID(agentID string) DeleteAllOption {
	return func(v url.Values) {
		v.Set("agent_id", agentID)
	}
}

type GraphOption func(url.Values)

func GraphWithUserID(userID string) GraphOption {
	return func(v url.Values) {
		v.Set("user_id", userID)
	}
}

func GraphWithAgentID(agentID string) GraphOption {
	return func(v url.Values) {
		v.Set("agent_id", agentID)
	}
}
