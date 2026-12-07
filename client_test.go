package memoid

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync"
	"testing"
	"time"
)

type recordedRequest struct {
	Method string
	Path   string
	Query  string
	Body   []byte
	Auth   string
}

type reply struct {
	status int
	body   string
}

type recorder struct {
	mu   sync.Mutex
	reqs []recordedRequest
}

func (r *recorder) all() []recordedRequest {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recordedRequest(nil), r.reqs...)
}

func newTestClient(t *testing.T, replies ...reply) (*Client, *recorder) {
	t.Helper()
	rec := &recorder{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		rec.mu.Lock()
		i := len(rec.reqs)
		rec.reqs = append(rec.reqs, recordedRequest{
			Method: r.Method,
			Path:   r.URL.EscapedPath(),
			Query:  r.URL.RawQuery,
			Body:   body,
			Auth:   r.Header.Get("Authorization"),
		})
		rec.mu.Unlock()
		rep := reply{status: http.StatusOK, body: `{"message":"ok"}`}
		if i < len(replies) {
			rep = replies[i]
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(rep.status)
		_, _ = io.WriteString(w, rep.body)
	}))
	t.Cleanup(srv.Close)
	return NewClient("test-key", WithBaseURL(srv.URL)), rec
}

func assertRequest(t *testing.T, got recordedRequest, method, path, query, body string) {
	t.Helper()
	if got.Method != method {
		t.Errorf("method = %s, want %s", got.Method, method)
	}
	if got.Path != path {
		t.Errorf("path = %s, want %s", got.Path, path)
	}
	if got.Auth != "Bearer test-key" {
		t.Errorf("authorization = %q", got.Auth)
	}
	gotQ, err := url.ParseQuery(got.Query)
	if err != nil {
		t.Fatalf("bad query %q: %v", got.Query, err)
	}
	wantQ, _ := url.ParseQuery(query)
	if !reflect.DeepEqual(gotQ, wantQ) {
		t.Errorf("query = %v, want %v", gotQ, wantQ)
	}
	if body == "" {
		if len(got.Body) != 0 {
			t.Errorf("body = %s, want none", got.Body)
		}
		return
	}
	var gotB, wantB interface{}
	if err := json.Unmarshal(got.Body, &gotB); err != nil {
		t.Fatalf("request body is not JSON: %s", got.Body)
	}
	if err := json.Unmarshal([]byte(body), &wantB); err != nil {
		t.Fatalf("bad expected body: %v", err)
	}
	if !reflect.DeepEqual(gotB, wantB) {
		t.Errorf("body = %s, want %s", got.Body, body)
	}
}

type apiCase struct {
	name   string
	reply  string
	call   func(ctx context.Context, c *Client) (interface{}, error)
	method string
	path   string
	query  string
	body   string
	check  func(t *testing.T, got interface{})
}

func TestEndpoints(t *testing.T) {
	cases := []apiCase{
		{
			name:  "Add",
			reply: `{"results":[{"id":"m1","memory":"Likes tea","event":"ADD"},{"id":"m2","memory":"Lives in Pune","event":"UPDATE","previous_memory":"Lives in Mumbai","graph_data":{"entities":[{"uid":"0x1","name":"Pune","type":"city"}],"relationships":[{"subject":"user","predicate":"lives_in","object":"Pune","memory_id":"m2"}]}}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Add(ctx, []Message{{Role: "user", Content: "I moved to Pune"}},
					WithUserID("u1"), WithAgentID("a1"), WithRunID("r1"), WithProjectID("p1"),
					WithMetadata(map[string]interface{}{"source": "chat"}),
					WithInfer(false), WithExtractGraph(true),
					WithInstructions("only facts"), WithUpdateInstructions("keep latest"))
			},
			method: "POST", path: "/v1/memories",
			body: `{"messages":[{"role":"user","content":"I moved to Pune"}],"user_id":"u1","agent_id":"a1","run_id":"r1","project_id":"p1","metadata":{"source":"chat"},"infer":false,"extract_graph":true,"instructions":"only facts","update_instructions":"keep latest"}`,
			check: func(t *testing.T, got interface{}) {
				res := got.([]AddResult)
				if len(res) != 2 || res[0].ID != "m1" || res[0].Event != EventAdd {
					t.Fatalf("results = %+v", res)
				}
				if res[1].Event != EventUpdate || res[1].PreviousMemory != "Lives in Mumbai" {
					t.Errorf("update result = %+v", res[1])
				}
				g := res[1].GraphData
				if g == nil || len(g.Entities) != 1 || g.Entities[0].Name != "Pune" || g.Relationships[0].Predicate != "lives_in" {
					t.Errorf("graph_data = %+v", g)
				}
			},
		},
		{
			name:  "Add leaves infer to the API default",
			reply: `{"results":[]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Add(ctx, []Message{{Role: "user", Content: "hi"}}, WithUserID("u1"))
			},
			method: "POST", path: "/v1/memories",
			body: `{"messages":[{"role":"user","content":"hi"}],"user_id":"u1"}`,
			check: func(t *testing.T, got interface{}) {
				if res := got.([]AddResult); len(res) != 0 {
					t.Errorf("results = %+v", res)
				}
			},
		},
		{
			name:  "Get",
			reply: `{"id":"m1","memory":"Likes tea","hash":"abc","user_id":"u1","event_date":"2024-05-01","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-02T10:00:00+05:30"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Get(ctx, "m1")
			},
			method: "GET", path: "/v1/memories/m1",
			check: func(t *testing.T, got interface{}) {
				m := got.(*Memory)
				if m.ID != "m1" || m.Hash != "abc" || m.UserID != "u1" || m.EventDate != "2024-05-01" {
					t.Errorf("memory = %+v", m)
				}
				if m.CreatedAt == nil || !m.CreatedAt.Equal(time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)) {
					t.Errorf("created_at = %v", m.CreatedAt)
				}
			},
		},
		{
			name:  "GetAll",
			reply: `{"results":[{"id":"m1","memory":"a","user_id":"u1","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"},{"id":"m2","memory":"b","user_id":"u1","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetAll(ctx, GetAllWithUserID("u1"), GetAllWithAgentID("a1"), GetAllWithRunID("r1"), GetAllWithProjectID("p1"))
			},
			method: "GET", path: "/v1/memories", query: "user_id=u1&agent_id=a1&run_id=r1&project_id=p1",
			check: func(t *testing.T, got interface{}) {
				res := got.([]Memory)
				if len(res) != 2 || res[1].ID != "m2" || res[1].Memory != "b" {
					t.Errorf("memories = %+v", res)
				}
			},
		},
		{
			name:  "Search",
			reply: `{"results":[{"id":"m1","memory":"Vegetarian","score":0.91,"user_id":"u1","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Search(ctx, "diet?", SearchWithUserID("u1"), SearchWithLimit(5), SearchWithThreshold(0.4),
					SearchWithFilters(map[string]interface{}{"source": "chat"}))
			},
			method: "POST", path: "/v1/search",
			body: `{"query":"diet?","user_id":"u1","limit":5,"threshold":0.4,"filters":{"source":"chat"}}`,
			check: func(t *testing.T, got interface{}) {
				res := got.([]SearchResult)
				if len(res) != 1 || res[0].Score != 0.91 || res[0].Memory != "Vegetarian" {
					t.Errorf("results = %+v", res)
				}
			},
		},
		{
			name:  "Recall",
			reply: `{"memories":[{"id":"m1","memory":"Works at Acme","score":0.8,"created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"}],"entities":[{"name":"Acme","type":"company","mention_count":3,"memory_ids":["m1"]}],"relationships":[{"subject":"user","predicate":"works_at","object":"Acme","strength":0.5,"memory_id":"m1"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Recall(ctx, "where does she work", "u1", RecallWithProjectID("p1"), RecallWithMemoryLimit(3), RecallWithThreshold(0.5), RecallWithGraph(true))
			},
			method: "POST", path: "/v1/recall",
			body: `{"query":"where does she work","user_id":"u1","project_id":"p1","memory_limit":3,"threshold":0.5,"include_graph":true}`,
			check: func(t *testing.T, got interface{}) {
				r := got.(*RecallResult)
				if len(r.Memories) != 1 || r.Memories[0].ID != "m1" {
					t.Errorf("memories = %+v", r.Memories)
				}
				if len(r.Entities) != 1 || r.Entities[0].MentionCount != 3 || r.Entities[0].MemoryIDs[0] != "m1" {
					t.Errorf("entities = %+v", r.Entities)
				}
				if len(r.Relationships) != 1 || r.Relationships[0].Strength != 0.5 {
					t.Errorf("relationships = %+v", r.Relationships)
				}
			},
		},
		{
			name:  "Recall without graph",
			reply: `{"memories":[]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Recall(ctx, "q", "u1")
			},
			method: "POST", path: "/v1/recall",
			body: `{"query":"q","user_id":"u1","include_graph":false}`,
			check: func(t *testing.T, got interface{}) {
				r := got.(*RecallResult)
				if len(r.Memories) != 0 || r.Entities != nil || r.Relationships != nil {
					t.Errorf("recall = %+v", r)
				}
			},
		},
		{
			name:  "GetUserContext",
			reply: `{"memories":[{"id":"m1","memory":"a","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"}],"entities":[{"name":"Acme","type":"company"}],"relationships":null,"stats":{"total_memories":1,"total_entities":1,"total_relationships":0}}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetUserContext(ctx, "u1", ContextWithAgentID("a1"), ContextWithLimit(50))
			},
			method: "GET", path: "/v1/context", query: "user_id=u1&agent_id=a1&limit=50",
			check: func(t *testing.T, got interface{}) {
				uc := got.(*UserContext)
				if len(uc.Memories) != 1 || len(uc.Entities) != 1 || uc.Relationships != nil {
					t.Errorf("context = %+v", uc)
				}
				if uc.Stats != (ContextStats{TotalMemories: 1, TotalEntities: 1}) {
					t.Errorf("stats = %+v", uc.Stats)
				}
			},
		},
		{
			name:  "Update sends text",
			reply: `{"id":"m1","memory":"Likes green tea","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-03T10:00:00Z"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.Update(ctx, "m1", "Likes green tea", map[string]interface{}{"k": "v"})
			},
			method: "PUT", path: "/v1/memories/m1",
			body: `{"text":"Likes green tea","metadata":{"k":"v"}}`,
			check: func(t *testing.T, got interface{}) {
				if m := got.(*Memory); m.Memory != "Likes green tea" {
					t.Errorf("memory = %+v", m)
				}
			},
		},
		{
			name:  "Delete",
			reply: `{"message":"memory deleted successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.Delete(ctx, "m1")
			},
			method: "DELETE", path: "/v1/memories/m1",
		},
		{
			name:  "DeleteAll",
			reply: `{"message":"memories deleted successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.DeleteAll(ctx, DeleteAllWithUserID("u1"), DeleteAllWithProjectID("p1"))
			},
			method: "DELETE", path: "/v1/memories", query: "user_id=u1&project_id=p1",
		},
		{
			name:  "History reads a bare array",
			reply: `[{"id":"h1","memory_id":"m1","org_id":"o1","new_memory":"Likes tea","event":"ADD","created_at":"2024-05-01T10:00:00Z"},{"id":"h2","memory_id":"m1","org_id":"o1","prev_memory":"Likes tea","new_memory":"Likes green tea","event":"UPDATE","created_at":"2024-05-03T10:00:00Z"}]`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.History(ctx, "m1")
			},
			method: "GET", path: "/v1/memories/m1/history",
			check: func(t *testing.T, got interface{}) {
				h := got.([]MemoryHistory)
				if len(h) != 2 || h[1].Event != EventUpdate || h[1].PrevMemory != "Likes tea" || h[1].NewMemory != "Likes green tea" || h[0].CreatedAt == nil {
					t.Errorf("history = %+v", h)
				}
			},
		},
		{
			name:  "BatchUpdate",
			reply: `{"message":"batch update successful"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.BatchUpdate(ctx, []BatchUpdateItem{{ID: "m1", Memory: "one"}, {ID: "m2", Memory: "two", Metadata: map[string]interface{}{"k": "v"}}})
			},
			method: "PUT", path: "/v1/batch",
			body: `{"memories":[{"memory_id":"m1","text":"one"},{"memory_id":"m2","text":"two","metadata":{"k":"v"}}]}`,
		},
		{
			name:  "BatchDelete",
			reply: `{"message":"batch delete successful"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.BatchDelete(ctx, []string{"m1", "m2"})
			},
			method: "DELETE", path: "/v1/batch",
			body: `{"memories":[{"memory_id":"m1"},{"memory_id":"m2"}]}`,
		},
		{
			name:  "Feedback",
			reply: `{"message":"feedback received"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.Feedback(ctx, "m1", "NEGATIVE", "wrong fact")
			},
			method: "POST", path: "/v1/feedback",
			body: `{"memory_id":"m1","feedback":"NEGATIVE","feedback_reason":"wrong fact"}`,
		},
		{
			name:  "GetUsers",
			reply: `{"results":[{"type":"user","name":"u1"},{"type":"user","name":"u2"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetUsers(ctx)
			},
			method: "GET", path: "/v1/entities",
			check: func(t *testing.T, got interface{}) {
				if u := got.([]string); !reflect.DeepEqual(u, []string{"u1", "u2"}) {
					t.Errorf("users = %v", u)
				}
			},
		},
		{
			name:  "DeleteUser escapes the ID",
			reply: `{"message":"entity deleted successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.DeleteUser(ctx, "user 1/x")
			},
			method: "DELETE", path: "/v1/entities/user/user%201%2Fx",
		},
		{
			name:  "GetProjects reads a bare array",
			reply: `[{"id":"p1","org_id":"o1","name":"Shop","custom_instructions":"Be brief","custom_categories":"food, travel,","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"},{"id":"p2","org_id":"o1","name":"Bare","created_at":"2024-05-01T10:00:00Z","updated_at":"2024-05-01T10:00:00Z"}]`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetProjects(ctx)
			},
			method: "GET", path: "/v1/projects",
			check: func(t *testing.T, got interface{}) {
				ps := got.([]Project)
				if len(ps) != 2 || ps[0].ID != "p1" || ps[0].CustomInstructions != "Be brief" {
					t.Fatalf("projects = %+v", ps)
				}
				if !reflect.DeepEqual(ps[0].CustomCategories, []string{"food", "travel"}) {
					t.Errorf("categories = %#v", ps[0].CustomCategories)
				}
				if ps[1].CustomCategories == nil || len(ps[1].CustomCategories) != 0 {
					t.Errorf("empty categories = %#v", ps[1].CustomCategories)
				}
			},
		},
		{
			name:  "GetProject",
			reply: `{"id":"p1","name":"Shop","custom_categories":"food"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetProject(ctx, "p1")
			},
			method: "GET", path: "/v1/projects/p1",
			check: func(t *testing.T, got interface{}) {
				p := got.(*Project)
				if p.Name != "Shop" || !reflect.DeepEqual(p.CustomCategories, []string{"food"}) {
					t.Errorf("project = %+v", p)
				}
			},
		},
		{
			name:  "CreateProject with name only",
			reply: `{"id":"p1","name":"Shop"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.CreateProject(ctx, "Shop")
			},
			method: "POST", path: "/v1/projects",
			body: `{"name":"Shop"}`,
			check: func(t *testing.T, got interface{}) {
				if p := got.(*Project); p.ID != "p1" {
					t.Errorf("project = %+v", p)
				}
			},
		},
		{
			name:  "UpdateProject uses PATCH",
			reply: `{"id":"p1","name":"New","custom_categories":""}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.UpdateProject(ctx, "p1", UpdateProjectName("New"), UpdateProjectCategories(nil))
			},
			method: "PATCH", path: "/v1/projects/p1",
			body: `{"name":"New","custom_categories":[]}`,
			check: func(t *testing.T, got interface{}) {
				p := got.(*Project)
				if p.Name != "New" || len(p.CustomCategories) != 0 {
					t.Errorf("project = %+v", p)
				}
			},
		},
		{
			name:  "UpdateProject can clear instructions",
			reply: `{"id":"p1","name":"Shop"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.UpdateProject(ctx, "p1", UpdateProjectInstructions(""))
			},
			method: "PATCH", path: "/v1/projects/p1",
			body: `{"custom_instructions":""}`,
		},
		{
			name:  "DeleteProject",
			reply: `{"message":"project deleted successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.DeleteProject(ctx, "p1")
			},
			method: "DELETE", path: "/v1/projects/p1",
		},
		{
			name:  "AddGraphEntity",
			reply: `{"uid":"0x1","name":"Acme","type":"company","org_id":"o1","user_id":"u1"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.AddGraphEntity(ctx, AddEntityRequest{Name: "Acme", Type: "company", UserID: "u1"})
			},
			method: "POST", path: "/v1/graph/entities",
			body: `{"name":"Acme","type":"company","user_id":"u1"}`,
			check: func(t *testing.T, got interface{}) {
				if e := got.(*GraphEntity); e.UID != "0x1" || e.OrgID != "o1" {
					t.Errorf("entity = %+v", e)
				}
			},
		},
		{
			name:  "GetGraphEntities",
			reply: `{"results":[{"uid":"0x1","name":"Acme","type":"company","memory_ids":["m1"]}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetGraphEntities(ctx, 10)
			},
			method: "GET", path: "/v1/graph/entities", query: "limit=10",
			check: func(t *testing.T, got interface{}) {
				if es := got.([]GraphEntity); len(es) != 1 || es[0].Name != "Acme" || es[0].MemoryIDs[0] != "m1" {
					t.Errorf("entities = %+v", es)
				}
			},
		},
		{
			name:  "GetGraphEntities without limit",
			reply: `{"results":[]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetGraphEntities(ctx, 0)
			},
			method: "GET", path: "/v1/graph/entities",
		},
		{
			name:  "GetGraphEntity",
			reply: `{"entity":{"uid":"0x1","name":"Jane Doe","type":"person"},"relationships":[{"subject":"Jane Doe","predicate":"works_at","object":"Acme"}],"connected":[{"uid":"0x2","name":"Acme","type":"company"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetGraphEntity(ctx, "Jane Doe")
			},
			method: "GET", path: "/v1/graph/entities/Jane%20Doe",
			check: func(t *testing.T, got interface{}) {
				ec := got.(*GraphEntityContext)
				if ec.Entity == nil || ec.Entity.Name != "Jane Doe" || len(ec.Relationships) != 1 || ec.Connected[0].Name != "Acme" {
					t.Errorf("entity context = %+v", ec)
				}
			},
		},
		{
			name:  "DeleteGraphEntity",
			reply: `{"message":"entity deleted successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.DeleteGraphEntity(ctx, "Acme")
			},
			method: "DELETE", path: "/v1/graph/entities/Acme",
		},
		{
			name:  "AddGraphRelationship",
			reply: `{"message":"relationship added successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.AddGraphRelationship(ctx, AddRelationshipRequest{Subject: "Jane", SubjectType: "person", Predicate: "works_at", Object: "Acme", ObjectType: "company", MemoryID: "m1"})
			},
			method: "POST", path: "/v1/graph/relationships",
			body: `{"subject":"Jane","subject_type":"person","predicate":"works_at","object":"Acme","object_type":"company","memory_id":"m1"}`,
		},
		{
			name:  "GetGraphRelationships",
			reply: `{"results":[{"subject":"Jane","predicate":"works_at","object":"Acme","memory_id":"m1"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetGraphRelationships(ctx, 25)
			},
			method: "GET", path: "/v1/graph/relationships", query: "limit=25",
			check: func(t *testing.T, got interface{}) {
				if rs := got.([]GraphRelationship); len(rs) != 1 || rs[0].Object != "Acme" || rs[0].MemoryID != "m1" {
					t.Errorf("relationships = %+v", rs)
				}
			},
		},
		{
			name:  "DeleteGraphRelationship",
			reply: `{"message":"relationship deleted successfully"}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return nil, c.DeleteGraphRelationship(ctx, "Jane", "works_at", "Acme Inc")
			},
			method: "DELETE", path: "/v1/graph/relationships", query: "subject=Jane&predicate=works_at&object=Acme+Inc",
		},
		{
			name:  "QueryGraph",
			reply: `{"results":[{"name":"Acme","type":"company"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.QueryGraph(ctx, "Jane", 3)
			},
			method: "POST", path: "/v1/graph/query",
			body: `{"entity":"Jane","depth":3}`,
			check: func(t *testing.T, got interface{}) {
				if es := got.([]GraphEntity); len(es) != 1 || es[0].Name != "Acme" {
					t.Errorf("entities = %+v", es)
				}
			},
		},
		{
			name:  "SearchGraph",
			reply: `{"results":[{"name":"Acme","type":"company"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.SearchGraph(ctx, "acm", 0)
			},
			method: "POST", path: "/v1/graph/search",
			body: `{"query":"acm"}`,
			check: func(t *testing.T, got interface{}) {
				if es := got.([]GraphEntity); len(es) != 1 {
					t.Errorf("entities = %+v", es)
				}
			},
		},
		{
			name:  "ExtractKnowledge",
			reply: `{"entities":[{"uid":"0x1","name":"Acme","type":"company","org_id":"o1","user_id":"u1"}],"relationships":[{"subject":"Jane","predicate":"works_at","object":"Acme","memory_id":"m1"}]}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.ExtractKnowledge(ctx, ExtractRequest{Text: "Jane works at Acme", MemoryID: "m1", UserID: "u1"})
			},
			method: "POST", path: "/v1/graph/extract",
			body: `{"text":"Jane works at Acme","memory_id":"m1","user_id":"u1"}`,
			check: func(t *testing.T, got interface{}) {
				r := got.(*ExtractResult)
				if len(r.Entities) != 1 || r.Entities[0].UserID != "u1" || len(r.Relationships) != 1 {
					t.Errorf("extract = %+v", r)
				}
			},
		},
		{
			name:  "GetUsageStats",
			reply: `{"stats":{"total_api_calls":120,"successful_calls":118,"failed_calls":2,"avg_latency_ms":45.5,"total_memories":30,"top_endpoints":[{"endpoint":"/v1/search","count":80}]},"period":{"from":"2024-04-01T00:00:00Z","to":"2024-05-01T00:00:00Z","days":30},"limits":{"tier":"free","rate_limit_per_minute":60,"max_memories":1000,"embedding_dimension":1536}}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetUsageStats(ctx)
			},
			method: "GET", path: "/v1/usage/stats",
			check: func(t *testing.T, got interface{}) {
				u := got.(*UsageStats)
				if u.Stats.TotalAPICalls != 120 || u.Stats.FailedCalls != 2 || u.Stats.AvgLatencyMs != 45.5 || u.Stats.TopEndpoints[0].Count != 80 {
					t.Errorf("stats = %+v", u.Stats)
				}
				if u.Period.Days != 30 || u.Period.To.IsZero() {
					t.Errorf("period = %+v", u.Period)
				}
				if u.Limits != (UsageLimits{Tier: "free", RateLimitPerMinute: 60, MaxMemories: 1000, EmbeddingDimension: 1536}) {
					t.Errorf("limits = %+v", u.Limits)
				}
			},
		},
		{
			name:  "GetUsageDaily",
			reply: `{"usage":[{"date":"2024-05-01","calls":12},{"date":"2024-05-02","calls":7}],"days":30}`,
			call: func(ctx context.Context, c *Client) (interface{}, error) {
				return c.GetUsageDaily(ctx, 0)
			},
			method: "GET", path: "/v1/usage/daily",
			check: func(t *testing.T, got interface{}) {
				d := got.([]DailyUsage)
				if len(d) != 2 || d[0].Date != "2024-05-01" || d[1].Calls != 7 {
					t.Errorf("daily = %+v", d)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			c, rec := newTestClient(t, reply{status: http.StatusOK, body: tc.reply})
			got, err := tc.call(context.Background(), c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			reqs := rec.all()
			if len(reqs) != 1 {
				t.Fatalf("got %d requests, want 1", len(reqs))
			}
			assertRequest(t, reqs[0], tc.method, tc.path, tc.query, tc.body)
			if tc.check != nil {
				tc.check(t, got)
			}
		})
	}
}

func TestCreateProjectWithOptionsPatches(t *testing.T) {
	c, rec := newTestClient(t,
		reply{http.StatusOK, `{"id":"p1","name":"Shop"}`},
		reply{http.StatusOK, `{"id":"p1","name":"Shop","custom_instructions":"Be brief","custom_categories":"food,travel"}`},
	)
	p, err := c.CreateProject(context.Background(), "Shop",
		ProjectWithInstructions("Be brief"), ProjectWithCategories([]string{"food", "travel"}))
	if err != nil {
		t.Fatal(err)
	}
	reqs := rec.all()
	if len(reqs) != 2 {
		t.Fatalf("got %d requests, want 2", len(reqs))
	}
	assertRequest(t, reqs[0], "POST", "/v1/projects", "", `{"name":"Shop"}`)
	assertRequest(t, reqs[1], "PATCH", "/v1/projects/p1", "", `{"custom_instructions":"Be brief","custom_categories":["food","travel"]}`)
	if p.CustomInstructions != "Be brief" || !reflect.DeepEqual(p.CustomCategories, []string{"food", "travel"}) {
		t.Errorf("project = %+v", p)
	}
}

func TestCreateProjectReturnsProjectWhenPatchFails(t *testing.T) {
	c, _ := newTestClient(t,
		reply{http.StatusOK, `{"id":"p1","name":"Shop"}`},
		reply{http.StatusBadRequest, `{"message":"custom_instructions can be at most 4,000 characters"}`},
	)
	p, err := c.CreateProject(context.Background(), "Shop", ProjectWithInstructions("too long"))
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("err = %v", err)
	}
	if p == nil || p.ID != "p1" {
		t.Fatalf("project = %+v, want the created project", p)
	}
}

func TestNullResponsesAreNotFound(t *testing.T) {
	calls := map[string]func(context.Context, *Client) error{
		"Get": func(ctx context.Context, c *Client) error {
			_, err := c.Get(ctx, "missing")
			return err
		},
		"Update": func(ctx context.Context, c *Client) error {
			_, err := c.Update(ctx, "missing", "x", nil)
			return err
		},
		"UpdateProject": func(ctx context.Context, c *Client) error {
			_, err := c.UpdateProject(ctx, "missing", UpdateProjectName("x"))
			return err
		},
	}
	for name, call := range calls {
		call := call
		t.Run(name, func(t *testing.T) {
			c, _ := newTestClient(t, reply{http.StatusOK, "null"})
			err := call(context.Background(), c)
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
				t.Errorf("err = %v, want 404 APIError", err)
			}
		})
	}
}

func TestQuotaError(t *testing.T) {
	c, _ := newTestClient(t, reply{http.StatusPaymentRequired, `{"message":"You have used all 1000 memory adds this month.","kind":"adds","used":1000,"limit":1000,"plan":"free","resets_at":"2024-06-01T00:00:00Z"}`})
	_, err := c.Add(context.Background(), []Message{{Role: "user", Content: "hi"}}, WithUserID("u1"))
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}
	want := APIError{
		StatusCode: http.StatusPaymentRequired,
		Message:    "You have used all 1000 memory adds this month.",
		Kind:       "adds",
		Used:       1000,
		Limit:      1000,
		Plan:       "free",
		ResetsAt:   time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
	}
	if !apiErr.ResetsAt.Equal(want.ResetsAt) {
		t.Errorf("resets_at = %v", apiErr.ResetsAt)
	}
	apiErr.ResetsAt, want.ResetsAt = time.Time{}, time.Time{}
	if *apiErr != want {
		t.Errorf("error = %+v, want %+v", *apiErr, want)
	}
}

func TestErrorBodies(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		message string
	}{
		{"rate limit", http.StatusTooManyRequests, `{"message":"rate limit exceeded"}`, "rate limit exceeded"},
		{"too large", http.StatusRequestEntityTooLarge, `{"message":"messages are too long."}`, "messages are too long."},
		{"bad request", http.StatusBadRequest, `{"message":"user_id is required"}`, "user_id is required"},
		{"non-JSON body", http.StatusBadGateway, "Bad Gateway\n", "Bad Gateway"},
		{"empty body", http.StatusServiceUnavailable, "", "Service Unavailable"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newTestClient(t, reply{tc.status, tc.body})
			_, err := c.Search(context.Background(), "q", SearchWithUserID("u1"))
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if apiErr.StatusCode != tc.status || apiErr.Message != tc.message {
				t.Errorf("error = %+v", apiErr)
			}
			if apiErr.Kind != "" || apiErr.Used != 0 {
				t.Errorf("quota fields set on %d: %+v", tc.status, apiErr)
			}
		})
	}
}
