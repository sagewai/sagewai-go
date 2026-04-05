# Sagewai Go Client

Official Go client for the [Sagewai](https://sagewai.ai) agent infrastructure platform.

Sagewai's official client libraries exist to make integration seamless for developers in every language. They provide typed interfaces, proper authentication (API key, JWT, OAuth), error handling, and streaming support -- so you can build on Sagewai without needing to work directly with HTTP endpoints.


## Install

```bash
go get github.com/sagewai/sagewai-go
```

Requires Go 1.24+.


## Quick Start

```go
package main

import (
    "context"
    "fmt"
    sagewai "github.com/sagewai/sagewai-go"
)

func main() {
    client := sagewai.NewClient(
        sagewai.WithBaseURL("http://localhost:8100"),
        sagewai.WithAPIKey("sk-harness-..."),
    )

    ctx := context.Background()
    response, err := client.Chat(ctx, &sagewai.ChatRequest{
        Model:    "gpt-4o",
        Messages: []sagewai.Message{{Role: "user", Content: "What is Sagewai?"}},
    })
    if err != nil {
        panic(err)
    }
    fmt.Println(response.Content)
}
```

## Streaming

```go
stream, err := client.ChatStream(ctx, &sagewai.ChatRequest{
    Model:    "claude-sonnet-4-5-20250929",
    Messages: []sagewai.Message{{Role: "user", Content: "Explain binary search"}},
})
if err != nil {
    panic(err)
}
defer stream.Close()

for chunk := range stream.Events() {
    fmt.Print(chunk.Delta)
}
```

## API

### Harness (LLM Proxy)

```go
response, _ := client.Chat(ctx, &sagewai.ChatRequest{...})
stream, _ := client.ChatStream(ctx, &sagewai.ChatRequest{...})
models, _ := client.ListModels(ctx)
```

### Registry (Agent Governance)

```go
agents, _ := client.ListAgents(ctx)
agent, _ := client.GetAgent(ctx, "support-agent")
_ = client.UpdateAgentConfig(ctx, "support-agent", &sagewai.ConfigUpdate{Model: "gpt-4o"})
```

### Observatory (Cost Tracking)

```go
spend, _ := client.GetSpend(ctx, &sagewai.SpendQuery{OrgID: "acme-corp"})
breakdown, _ := client.GetSpendBreakdown(ctx, &sagewai.SpendQuery{OrgID: "acme-corp"})
events, _ := client.GetAuditLog(ctx, &sagewai.AuditQuery{Limit: 100})
runs, _ := client.ListRuns(ctx, &sagewai.RunQuery{AgentName: "support-agent"})
```

### Gateway (Token Management)

```go
token, _ := client.CreateToken(ctx, &sagewai.CreateTokenRequest{
    AgentName: "support-agent",
    GrantorID: "admin",
})
tokens, _ := client.ListTokens(ctx)
_ = client.RevokeToken(ctx, token.TokenID)
```

## Context Support

All methods accept `context.Context` for cancellation and timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

response, err := client.Chat(ctx, request)
```

## Error Handling

```go
response, err := client.Chat(ctx, request)
if err != nil {
    var apiErr *sagewai.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API error %d: %s\n", apiErr.StatusCode, apiErr.Message)
    }
}
```


## Pillar Examples

### SDK Pillar -- Create and chat with an agent

```go
client := sagewai.NewClient(
    sagewai.WithBaseURL("http://localhost:8100"),
    sagewai.WithAPIKey("sk-..."),
)

resp, _ := client.Chat(ctx, &sagewai.ChatRequest{
    Model: "gpt-4o",
    Messages: []sagewai.ChatMessage{
        {Role: "system", Content: "You are a legal contract analyst."},
        {Role: "user", Content: "Summarize the key risks in this NDA."},
    },
})
fmt.Printf("Response: %s\nTokens: %d\n", resp.Content, resp.Usage.TotalTokens)
```

### Harness Pillar -- Cost governance

```go
spend, _ := client.GetSpend(ctx, "acme-corp")
fmt.Printf("Monthly spend: $%.2f\n", spend.MonthlyUSD)
```

### Registry Pillar -- Discover agents

```go
agents, _ := client.ListAgents(ctx)
for _, a := range agents {
    fmt.Printf("%s (%s) -- %v\n", a.Name, a.Model, a.Capabilities)
}
detail, _ := client.GetAgent(ctx, "support-agent")
fmt.Printf("Total runs: %d, Tools: %v\n", detail.TotalRuns, detail.Tools)
```

## Documentation

- [Sagewai Docs](https://docs.sagewai.ai)
- [OpenAPI Spec](https://github.com/sagewai/sagewai/blob/main/openapi/sagewai.yaml)
- [GitHub](https://github.com/sagewai/sagewai)

## License

AGPL-3.0. See [LICENSE](https://github.com/sagewai/sagewai/blob/main/LICENSE).

Built by [Ali Arda Diri](https://sagecurator.com)(https://sagewai.ai).
