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


## Architecture & security model

This client is a **thin wrapper** over the Sagewai REST API. It does
not execute workflows itself — it submits enqueue requests to a
Sagewai control plane and queries run status. The server's worker
fleet does the actual work.

### Two credential tiers

Sagewai separates credentials into two tiers:

- **Tier-1 (orchestration)** — the LLM key the Sagewai Agent uses
  for planning and dispatch. Lives on the worker process. Operators
  manage it with their existing infrastructure. **Clients never see
  Tier-1 keys.**
- **Tier-2 (user-task)** — per-customer credentials (Anthropic API
  keys, GitHub tokens, AWS keys, customer database URLs) that CLI
  agents and tools use inside the sandbox. **Clients never see
  Tier-2 plaintext either** — clients only reference Sealed Identity
  profiles by name (`security_profile_ref`).

Your client code holds the Sagewai server's API key (which
authenticates it to the control plane) and a list of Sealed Identity
profile names. It never holds the credentials those profiles contain.

For the full architecture model — five execution modes (0 / 1 / 2 /
3 / 3b), the trust boundary, audit and revocation primitives — see:

- <https://docs.sagewai.ai/docs/architecture> — user-facing
- <https://github.com/sagewai/platform/tree/main/docs/architecture> — canonical contract

### Enqueue API surface

A workflow run is enqueued with:

- `input_data` — the workflow input
- `execution_mode` — Mode 0 (Bare) / 1 (Sandboxed) / 2 (Identity) /
  3 (Full + CLI agent) / 3b (Full + JIT callback, planned)
- `security_profile_ref` (optional) — name of the Sealed Identity
  profile to inject into the sandbox at start
- `artifact_destination` (optional, Mode 3+) — where CLI agent
  output goes (GitHub repo, S3 bucket, mounted folder)

This client may not yet expose all of these fields. See the
[client-libraries tracking issue](https://github.com/sagewai/platform/issues/166)
for rollout status across all 17 wrapper repos.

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
