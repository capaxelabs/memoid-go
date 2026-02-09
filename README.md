# Memoid Go SDK

Go SDK for [Memoid](https://memoid.dev) - AI Memory Layer for intelligent applications.

## Installation

```bash
go get github.com/memoid/memoid-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    memoid "github.com/memoid/memoid-go"
)

func main() {
    client := memoid.NewClient("your-api-key")

    ctx := context.Background()

    // Add memory from conversation
    memories, err := client.Add(ctx, []memoid.Message{
        {Role: "user", Content: "I'm vegetarian and love Italian food"},
        {Role: "assistant", Content: "Great! I'll remember that."},
    }, memoid.WithUserID("user_123"))
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Added %d memories\n", len(memories))

    // Search memories
    results, err := client.Search(ctx, "What dietary restrictions?",
        memoid.SearchWithUserID("user_123"),
    )
    if err != nil {
        log.Fatal(err)
    }

    for _, result := range results {
        fmt.Printf("%s (score: %.2f)\n", result.Memory, result.Score)
    }
}
```

## API Reference

### Client Options

```go
client := memoid.NewClient("api-key",
    memoid.WithBaseURL("https://custom-api.example.com"),
    memoid.WithTimeout(60 * time.Second),
)
```

### Add Memories

```go
memories, err := client.Add(ctx, messages,
    memoid.WithUserID("user_123"),
    memoid.WithAgentID("agent_456"),
    memoid.WithMetadata(map[string]interface{}{"source": "chat"}),
)
```

### Get Memory

```go
memory, err := client.Get(ctx, "memory_id")
```

### Get All Memories

```go
memories, err := client.GetAll(ctx,
    memoid.GetAllWithUserID("user_123"),
    memoid.GetAllWithLimit(50),
    memoid.GetAllWithOffset(0),
)
```

### Search Memories

```go
results, err := client.Search(ctx, "query",
    memoid.SearchWithUserID("user_123"),
    memoid.SearchWithLimit(10),
)
```

### Update Memory

```go
memory, err := client.Update(ctx, "memory_id", "updated content", nil)
```

### Delete Memory

```go
err := client.Delete(ctx, "memory_id")
```

### Delete All Memories

```go
err := client.DeleteAll(ctx,
    memoid.DeleteAllWithUserID("user_123"),
)
```

### Get Knowledge Graph

```go
graph, err := client.GetGraph(ctx,
    memoid.GraphWithUserID("user_123"),
)

for _, entity := range graph.Entities {
    fmt.Printf("Entity: %s (%s)\n", entity.Name, entity.Type)
}
```

## License

MIT
