# Sagewai Go Client

Official Go client for the [Sagewai](https://sagewai.ai) agent infrastructure platform.

This is a **thin RPC wrapper**. It does not execute work — it submits enqueue requests to a Sagewai control plane and queries run status. The worker fleet is the only executor; the wrapper never holds Tier-2 secrets.

> Architecture: see [runtime topology](https://docs.sagewai.ai/docs/architecture/runtime-topology), [security tiers](https://docs.sagewai.ai/docs/architecture/security-tiers), [execution modes](https://docs.sagewai.ai/docs/architecture/execution-modes), [execution backends](https://docs.sagewai.ai/docs/architecture/sandbox-backends). Those docs are the contract.

## Security model

Sagewai has two credential tiers (see [security-tiers.md](https://docs.sagewai.ai/docs/architecture/security-tiers)). The wrapper sees **neither** in plaintext:

- **Tier 1** — orchestration keys, in worker process env. The wrapper never references these.
- **Tier 2** — user-task keys (Claude Code, GitHub tokens, AWS), in the sandbox's environment variables only. The wrapper only references Sealed *profile refs* (e.g. `acme-prod`).

`WorkflowRun.EffectiveEnvKeys` and `EffectiveSecretKeys` are **names only** — never values.

## Execution modes

Per [execution-modes.md](https://docs.sagewai.ai/docs/architecture/execution-modes):

- `bare` — Mode 0 — pure orchestration on the worker, no sandbox.
- `sandboxed` — Mode 1 — untrusted code, no customer creds.
- `identity` — Mode 2 — sandbox + Sealed identity (DB / API / S3 with customer creds).
- `full` — Mode 3 — CLI agent (Claude Code, Codex) + artifact destination.
- `full_jit` — Mode 3b — Mode 3 + JIT credential callbacks.

The wrapper exposes all five via the `ExecutionMode` constants.

## Install

```bash
go get github.com/sagewai/sagewai-go
```

Requires Go 1.24+.

## Quick Start (Mode 0 — planning)

```go
package main

import (
    "context"
    "fmt"
    sagewai "github.com/sagewai/sagewai-go"
)

func main() {
    client := sagewai.NewClient(
        sagewai.WithBaseURL("http://localhost:8000"),
        sagewai.WithAPIKey("sk-..."),
    )
    ctx := context.Background()

    resp, err := client.EnqueueRun(ctx, "summarise-brief", &sagewai.EnqueueRequest{
        InputData:     map[string]any{"brief": "Quarterly OKR draft for engineering"},
        ExecutionMode: sagewai.ExecutionModeBare,
    })
    if err != nil { panic(err) }
    fmt.Printf("enqueued run %s (%s)\n", resp.RunID, resp.Status)
}
```

## Mode 3 example — CLI agent (Claude Code building a portfolio site)

```go
resp, err := client.EnqueueRun(ctx, "build-portfolio-site", &sagewai.EnqueueRequest{
    InputData:          map[string]any{"brief": "minimalist Next.js portfolio"},
    ExecutionMode:      sagewai.ExecutionModeFull,
    SecurityProfileRef: "customer-acme",
    ArtifactDestination: &sagewai.ArtifactDestination{
        Type:   "github",
        Target: "acme/portfolio",
    },
})
if err != nil { panic(err) }
fmt.Printf("enqueued Mode 3 run %s\n", resp.RunID)
```

## Polling for completion

```go
run, err := client.GetWorkflowRun(ctx, resp.RunID)
if err != nil { panic(err) }
fmt.Printf("run %s status: %s\n", run.RunID, run.Status)
// EffectiveSecretKeys is NAMES only, e.g. ["ANTHROPIC_API_KEY", "GITHUB_TOKEN"].
fmt.Printf("secret keys (names only): %v\n", run.EffectiveSecretKeys)
```

## Legacy harness API

Chat / agent registry / spend / token methods still exist on the client unchanged. The reference below documents them, but a few signatures and types in the legacy sections have drifted from the actual `client.go` surface and will be reconciled in a follow-up. The Pillar Examples further down reflect the current API.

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
    sagewai.WithBaseURL("http://localhost:8000"),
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
- [REST API reference](https://docs.sagewai.ai/docs/api-reference/rest-api)
- [Sagewai docs](https://docs.sagewai.ai)

## Disclaimer

This software is provided **"AS IS", without warranty of any kind**, express or implied, including but not limited to the warranties of merchantability, fitness for a particular purpose, and noninfringement. In no event shall Sagecurator or any contributor be liable for any claim, damages, or other liability, whether in an action of contract, tort, or otherwise, arising from, out of, or in connection with the software or the use or other dealings in the software. You use it entirely at your own risk. See [LICENSE](LICENSE) (AGPL-3.0, sections 15 and 16) for the full warranty disclaimer and limitation of liability.

## License

AGPL-3.0. See [LICENSE](LICENSE).

Built by [Sagecurator](https://sagewai.ai).
