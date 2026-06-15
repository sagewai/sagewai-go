// Package sagewai provides an official Go client for the Sagewai agent
// infrastructure platform. It calls the Sagewai REST API — it does NOT
// embed the full Python SDK.
//
// License: AGPL-3.0
// Docs: https://docs.sagewai.ai
// OpenAPI: https://docs.sagewai.ai/docs/api-reference/rest-api
package sagewai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"io"
	"net/http"
	"time"
)

// AuthMethod determines how the client authenticates with the Sagewai server.
type AuthMethod int

const (
	// AuthAPIKey uses X-API-Key header.
	AuthAPIKey AuthMethod = iota
	// AuthJWT uses Authorization: Bearer <jwt> header.
	AuthJWT
	// AuthOAuth uses Authorization: Bearer <access_token> with optional refresh.
	AuthOAuth
)

// Client is the Sagewai API client.
type Client struct {
	baseURL    string
	authMethod AuthMethod
	apiKey     string
	jwtToken   string
	oauthToken string
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets the Sagewai server URL (default: http://localhost:8000).
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = url }
}

// WithAPIKey authenticates using an API key (X-API-Key header).
func WithAPIKey(key string) Option {
	return func(c *Client) { c.authMethod = AuthAPIKey; c.apiKey = key }
}

// WithJWT authenticates using a JWT token (Authorization: Bearer header).
func WithJWT(token string) Option {
	return func(c *Client) { c.authMethod = AuthJWT; c.jwtToken = token }
}

// WithOAuthToken authenticates using an OAuth access token.
func WithOAuthToken(token string) Option {
	return func(c *Client) { c.authMethod = AuthOAuth; c.oauthToken = token }
}

// WithTimeout sets the HTTP request timeout (default: 30s).
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.httpClient.Timeout = d }
}

// NewClient creates a Sagewai API client.
func NewClient(opts ...Option) *Client {
	c := &Client{
		baseURL:    "http://localhost:8000",
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// ── Types ───────────────────────────────────────────────────

// ChatMessage is a single message in a chat conversation.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest is the request body for chat completions.
type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Temperature float64       `json:"temperature,omitempty"`
}

// ChatResponse is the response from a chat completion.
type ChatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Content string // extracted from choices[0].message.content
	Usage   struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	}
}

// AgentSummary describes a registered agent.
type AgentSummary struct {
	Name         string   `json:"name"`
	Model        string   `json:"model"`
	Capabilities []string `json:"capabilities"`
	Strategy     string   `json:"strategy"`
}

// AgentDetail is the full agent detail from /admin/agents/{name}.
type AgentDetail struct {
	AgentSummary
	SystemPrompt  string   `json:"system_prompt"`
	MaxIterations int      `json:"max_iterations"`
	Tools         []string `json:"tools"`
	TotalRuns     int      `json:"total_runs"`
	Tags          []string `json:"tags"`
}

// TokenInfo describes an access token.
type TokenInfo struct {
	TokenID   string   `json:"token_id"`
	AgentName string   `json:"agent_name"`
	GrantorID string   `json:"grantor_id"`
	Scopes    []string `json:"scopes"`
	Status    string   `json:"status"`
	CreatedAt string   `json:"created_at"`
	ExpiresAt string   `json:"expires_at"`
}

// CreateTokenResponse is returned when creating a new token.
type CreateTokenResponse struct {
	Token     string `json:"token"`
	TokenID   string `json:"token_id"`
	AgentName string `json:"agent_name"`
}

// SpendSummary contains cost tracking data.
type SpendSummary struct {
	DailyUSD      float64 `json:"daily_usd"`
	MonthlyUSD    float64 `json:"monthly_usd"`
	TotalUSD      float64 `json:"total_usd"`
	TotalRequests int     `json:"total_requests"`
	TotalTokens   int     `json:"total_tokens"`
}

// ── Workflow runs (Sagewai 1.0 architecture) ────────────────

// ExecutionMode is the per-run execution mode taxonomy from
// docs/architecture/execution-modes.md (Mode 0/1/2/3/3b).
type ExecutionMode string

const (
	// ExecutionModeBare — Mode 0: inline on worker, no sandbox.
	ExecutionModeBare ExecutionMode = "bare"
	// ExecutionModeSandboxed — Mode 1: sandbox, no identity.
	ExecutionModeSandboxed ExecutionMode = "sandboxed"
	// ExecutionModeIdentity — Mode 2: sandbox + Sealed identity injected.
	ExecutionModeIdentity ExecutionMode = "identity"
	// ExecutionModeFull — Mode 3: + CLI agent + artifact destination.
	ExecutionModeFull ExecutionMode = "full"
	// ExecutionModeFullJIT — Mode 3b: + bidirectional JIT credential callback.
	ExecutionModeFullJIT ExecutionMode = "full_jit"
)

// ArtifactDestination configures where Mode 3+ CLI outputs are uploaded.
// Type is "github", "s3", "local", or "none". Target is the destination
// reference (repo URL, bucket name, or local path).
type ArtifactDestination struct {
	Type   string         `json:"type"`
	Target string         `json:"target,omitempty"`
	Extra  map[string]any `json:"extra,omitempty"`
}

// EnqueueRequest is the body of POST /api/v1/workflows/enqueue (the
// workflow_name is supplied separately by EnqueueRun and merged into the body).
type EnqueueRequest struct {
	InputData           any                  `json:"input_data,omitempty"`
	ExecutionMode       ExecutionMode        `json:"execution_mode"`
	SecurityProfileRef  string               `json:"security_profile_ref,omitempty"`
	SecurityOverrides   map[string]string    `json:"security_overrides,omitempty"`
	ArtifactDestination *ArtifactDestination `json:"artifact_destination,omitempty"`
}

// EnqueueResponse is the response from a successful enqueue.
type EnqueueResponse struct {
	RunID  string `json:"run_id"`
	Status string `json:"status"`
}

// WorkflowRun is the run-status payload returned by GET /workflows/runs/{id}.
// Effective env/secret keys are NAMES only — never plaintext values.
type WorkflowRun struct {
	WorkflowName        string               `json:"workflow_name"`
	RunID               string               `json:"run_id"`
	Status              string               `json:"status"`
	InputData           any                  `json:"input_data,omitempty"`
	OutputData          any                  `json:"output_data,omitempty"`
	StartedAt           *string              `json:"started_at,omitempty"`
	CompletedAt         *string              `json:"completed_at,omitempty"`
	ProjectID           string               `json:"project_id,omitempty"`
	ExecutionMode       ExecutionMode        `json:"execution_mode"`
	SecurityProfileRef  string               `json:"security_profile_ref,omitempty"`
	EffectiveEnvKeys    []string             `json:"effective_env_keys,omitempty"`
	EffectiveSecretKeys []string             `json:"effective_secret_keys,omitempty"`
	ArtifactDestination *ArtifactDestination `json:"artifact_destination,omitempty"`
}

// APIError is returned when the API responds with an error status.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("sagewai: API error %d: %s", e.StatusCode, e.Message)
}

// ── Harness (LLM Proxy) ────────────────────────────────────

// Chat sends a chat completion through the Sagewai harness.
func (c *Client) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	var raw struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			Message ChatMessage `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := c.post(ctx, "/v1/chat/completions", req, &raw); err != nil {
		return nil, err
	}
	resp := &ChatResponse{ID: raw.ID, Model: raw.Model, Usage: raw.Usage}
	if len(raw.Choices) > 0 {
		resp.Content = raw.Choices[0].Message.Content
	}
	return resp, nil
}

// ListModels returns available model IDs from the harness.
func (c *Client) ListModels(ctx context.Context) ([]string, error) {
	var raw struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/v1/models", &raw); err != nil {
		return nil, err
	}
	ids := make([]string, len(raw.Data))
	for i, m := range raw.Data {
		ids[i] = m.ID
	}
	return ids, nil
}

// ── Registry (Agent Governance) ─────────────────────────────

// ListAgents returns all registered agents.
func (c *Client) ListAgents(ctx context.Context) ([]AgentSummary, error) {
	var agents []AgentSummary
	if err := c.get(ctx, "/admin/agents", &agents); err != nil {
		return nil, err
	}
	return agents, nil
}

// GetAgent returns full detail for a specific agent.
func (c *Client) GetAgent(ctx context.Context, name string) (*AgentDetail, error) {
	var agent AgentDetail
	if err := c.get(ctx, "/admin/agents/"+url.PathEscape(name), &agent); err != nil {
		return nil, err
	}
	return &agent, nil
}

// ── Observatory (Cost Tracking) ─────────────────────────────

// GetSpend returns the spend summary.
func (c *Client) GetSpend(ctx context.Context, orgID string) (*SpendSummary, error) {
	path := "/api/v1/harness/spend"
	if orgID != "" {
		path += "?org_id=" + url.QueryEscape(orgID)
	}
	var spend SpendSummary
	if err := c.get(ctx, path, &spend); err != nil {
		return nil, err
	}
	return &spend, nil
}

// GetSpendBreakdown returns cost breakdown by model.
func (c *Client) GetSpendBreakdown(ctx context.Context, orgID string) (map[string]interface{}, error) {
	path := "/api/v1/harness/spend/breakdown"
	if orgID != "" {
		path += "?org_id=" + url.QueryEscape(orgID)
	}
	var breakdown map[string]interface{}
	if err := c.get(ctx, path, &breakdown); err != nil {
		return nil, err
	}
	return breakdown, nil
}

// ── Gateway (Token Management) ──────────────────────────────

// CreateToken creates an access token for an agent.
func (c *Client) CreateToken(ctx context.Context, agentName, grantorID string) (*CreateTokenResponse, error) {
	var resp CreateTokenResponse
	body := map[string]string{"agent_name": agentName, "grantor_id": grantorID}
	if err := c.post(ctx, "/gateway/tokens", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListTokens returns all access tokens, optionally filtered by agent.
func (c *Client) ListTokens(ctx context.Context, agentName string) ([]TokenInfo, error) {
	path := "/gateway/tokens"
	if agentName != "" {
		path += "?agent_name=" + url.QueryEscape(agentName)
	}
	var tokens []TokenInfo
	if err := c.get(ctx, path, &tokens); err != nil {
		return nil, err
	}
	return tokens, nil
}

// RevokeToken revokes an access token by ID.
func (c *Client) RevokeToken(ctx context.Context, tokenID string) error {
	return c.post(ctx, "/gateway/tokens/"+url.PathEscape(tokenID)+"/revoke", nil, nil)
}

// ── Workflow runs ───────────────────────────────────────────

// EnqueueRun submits a new run for a registered workflow via the canonical
// POST /api/v1/workflows/enqueue endpoint. The workflow_name is merged into
// the request body (it is NOT a path segment). The control plane persists a
// workflow_runs row in pending status; a worker claims it and executes per
// execution_mode. Returns 202 Accepted on success.
func (c *Client) EnqueueRun(ctx context.Context, workflowName string, req *EnqueueRequest) (*EnqueueResponse, error) {
	var resp EnqueueResponse
	body := struct {
		WorkflowName string `json:"workflow_name"`
		*EnqueueRequest
	}{WorkflowName: workflowName, EnqueueRequest: req}
	if err := c.post(ctx, "/api/v1/workflows/enqueue", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetWorkflowRun returns the current state of a workflow run. Effective
// env/secret keys are NAMES only — plaintext values never traverse the
// control plane (see docs/architecture/security-tiers.md).
func (c *Client) GetWorkflowRun(ctx context.Context, runID string) (*WorkflowRun, error) {
	var run WorkflowRun
	if err := c.get(ctx, "/workflows/runs/"+url.PathEscape(runID), &run); err != nil {
		return nil, err
	}
	return &run, nil
}

// ── Health ──────────────────────────────────────────────────

// Health checks if the Sagewai server is reachable.
func (c *Client) Health(ctx context.Context) (string, error) {
	var raw struct {
		Status string `json:"status"`
	}
	if err := c.get(ctx, "/api/v1/health/summary", &raw); err != nil {
		return "", err
	}
	return raw.Status, nil
}

// ── HTTP helpers ────────────────────────────────────────────

// setAuth applies the configured authentication to an HTTP request.
func (c *Client) setAuth(req *http.Request) {
	switch c.authMethod {
	case AuthAPIKey:
		req.Header.Set("X-API-Key", c.apiKey)
	case AuthJWT:
		req.Header.Set("Authorization", "Bearer "+c.jwtToken)
	case AuthOAuth:
		req.Header.Set("Authorization", "Bearer "+c.oauthToken)
	}
}

func (c *Client) get(ctx context.Context, path string, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	c.setAuth(req)
	return c.do(req, out)
}

func (c *Client) post(ctx context.Context, path string, body, out interface{}) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	c.setAuth(req)
	req.Header.Set("Content-Type", "application/json")
	return c.do(req, out)
}

func (c *Client) do(req *http.Request, out interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return &APIError{StatusCode: resp.StatusCode, Message: string(data)}
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}
