# Memoid Go SDK

Go client for the [Memoid](https://memoid.dev) memory API. Standard library only, Go 1.21+.

## Installation

```bash
go get github.com/capaxelabs/memoid-go
```

## Quick start

```go
package main

import (
    "context"
    "fmt"
    "log"

    memoid "github.com/capaxelabs/memoid-go"
)

func main() {
    client := memoid.NewClient("your-api-key")
    ctx := context.Background()

    results, err := client.Add(ctx, []memoid.Message{
        {Role: "user", Content: "I'm vegetarian and love Italian food"},
        {Role: "assistant", Content: "Got it. I'll remember that."},
    }, memoid.WithUserID("user_123"))
    if err != nil {
        log.Fatal(err)
    }
    for _, r := range results {
        fmt.Printf("%s: %s\n", r.Event, r.Memory)
    }

    found, err := client.Search(ctx, "What does the user eat?",
        memoid.SearchWithUserID("user_123"),
    )
    if err != nil {
        log.Fatal(err)
    }
    for _, m := range found {
        fmt.Printf("%s (score %.2f)\n", m.Memory, m.Score)
    }
}
```

## Client options

```go
client := memoid.NewClient("api-key",
    memoid.WithBaseURL("https://api.memoid.dev"),
    memoid.WithTimeout(60*time.Second),
)
```

## Memories

### Add

`WithUserID` is required. Each result has an `Event` of `ADD`, `UPDATE`, `DELETE` or `NONE`.

```go
results, err := client.Add(ctx, messages,
    memoid.WithUserID("user_123"),
    memoid.WithAgentID("agent_456"),
    memoid.WithProjectID("project_id"),
    memoid.WithMetadata(map[string]interface{}{"source": "chat"}),
    memoid.WithInstructions("Only keep food preferences"),
    memoid.WithExtractGraph(true),
)
```

`WithInfer(false)` stores the messages as given, without fact extraction.

### Search

`SearchWithUserID` is required.

```go
results, err := client.Search(ctx, "food preferences",
    memoid.SearchWithUserID("user_123"),
    memoid.SearchWithLimit(10),
    memoid.SearchWithThreshold(0.4),
)
```

### Recall

Search plus the graph entities linked to the matching memories, in one call.

```go
recall, err := client.Recall(ctx, "where does the user work", "user_123",
    memoid.RecallWithMemoryLimit(5),
    memoid.RecallWithGraph(true),
)
// recall.Memories, recall.Entities, recall.Relationships
```

### User context

A user's memories plus the graph entities and relationships for the whole org.

```go
uc, err := client.GetUserContext(ctx, "user_123", memoid.ContextWithLimit(200))
fmt.Println(len(uc.Memories), len(uc.Entities), len(uc.Relationships))
```

### Get, list, update, delete

```go
memory, err := client.Get(ctx, "memory_id")

// Needs at least one of user, agent, run or project ID.
// Returns up to 100 memories, newest first. There is no pagination.
memories, err := client.GetAll(ctx, memoid.GetAllWithUserID("user_123"))

memory, err = client.Update(ctx, "memory_id", "Likes green tea", nil)

err = client.Delete(ctx, "memory_id")
err = client.DeleteAll(ctx, memoid.DeleteAllWithUserID("user_123"))

history, err := client.History(ctx, "memory_id")
```

### Batch

```go
err := client.BatchUpdate(ctx, []memoid.BatchUpdateItem{
    {ID: "memory_1", Memory: "Likes green tea"},
    {ID: "memory_2", Memory: "Lives in Pune"},
})

err = client.BatchDelete(ctx, []string{"memory_1", "memory_2"})
```

## Users

```go
userIDs, err := client.GetUsers(ctx)   // user IDs that have memories
err = client.DeleteUser(ctx, "user_123") // deletes all of that user's memories
```

## Projects

```go
project, err := client.CreateProject(ctx, "Support bot",
    memoid.ProjectWithInstructions("Keep only product issues"),
    memoid.ProjectWithCategories([]string{"billing", "bugs"}),
)

projects, err := client.GetProjects(ctx)
project, err = client.GetProject(ctx, project.ID)

project, err = client.UpdateProject(ctx, project.ID,
    memoid.UpdateProjectName("Support"),
    memoid.UpdateProjectCategories([]string{"billing"}),
)

err = client.DeleteProject(ctx, project.ID)
```

Custom instructions can be at most 4,000 characters. `CustomCategories` is a `[]string`.

## Knowledge graph

```go
entity, err := client.AddGraphEntity(ctx, memoid.AddEntityRequest{Name: "Acme", Type: "company"})

err = client.AddGraphRelationship(ctx, memoid.AddRelationshipRequest{
    Subject: "Jane", SubjectType: "person",
    Predicate: "works_at",
    Object: "Acme", ObjectType: "company",
})

entities, err := client.GetGraphEntities(ctx, 100)
detail, err := client.GetGraphEntity(ctx, "Acme") // entity, relationships, connected
rels, err := client.GetGraphRelationships(ctx, 100)
related, err := client.QueryGraph(ctx, "Jane", 2)
matches, err := client.SearchGraph(ctx, "acm", 20)

extracted, err := client.ExtractKnowledge(ctx, memoid.ExtractRequest{
    Text:   "Jane works at Acme in Pune",
    UserID: "user_123",
})

err = client.DeleteGraphRelationship(ctx, "Jane", "works_at", "Acme")
err = client.DeleteGraphEntity(ctx, "Acme")
```

## Usage

```go
usage, err := client.GetUsageStats(ctx)
fmt.Println(usage.Stats.TotalAPICalls, usage.Limits.Tier)

// The API always returns the last 30 days and ignores the days argument.
daily, err := client.GetUsageDaily(ctx, 30)
```

## Errors

Any non-2xx response returns a `*memoid.APIError` with `StatusCode` and `Message`.
A 402 means the monthly quota is used up and also sets `Kind`, `Used`, `Limit`, `Plan` and `ResetsAt`.

```go
_, err := client.Add(ctx, messages, memoid.WithUserID("user_123"))

var apiErr *memoid.APIError
if errors.As(err, &apiErr) {
    switch apiErr.StatusCode {
    case http.StatusPaymentRequired:
        fmt.Printf("Out of %s. Resets on %s.\n", apiErr.Kind, apiErr.ResetsAt.Format("Jan 2"))
    case http.StatusTooManyRequests:
        // rate limited, retry later
    case http.StatusRequestEntityTooLarge:
        // split the conversation into smaller requests
    }
}
```

## License

MIT
