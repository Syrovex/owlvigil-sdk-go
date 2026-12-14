package gateway

import (
	"context"
	"errors"
	"net/http"

	owlvigil "github.com/Syrovex/owlvigil-sdk-go"
)

// AnthropicMessageRequest is the request body for Anthropic-compatible messages.
type AnthropicMessageRequest struct {
	Model     string             `json:"model"`
	Messages  []AnthropicMessage `json:"messages"`
	MaxTokens int                `json:"max_tokens,omitempty"`
	Stream    bool               `json:"stream,omitempty"`
}

// AnthropicMessage is an Anthropic-compatible message.
type AnthropicMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// AnthropicMessageResponse is returned by Anthropic-compatible message calls.
type AnthropicMessageResponse struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Role    string `json:"role"`
	Model   string `json:"model"`
	Content any    `json:"content"`
}

// AnthropicModel describes a model returned by GET /anthropic/v1/models.
type AnthropicModel struct {
	ID          string `json:"id"`
	Type        string `json:"type,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Created     int64  `json:"created,omitempty"`
}

// AnthropicModelsResponse is returned by ListAnthropicModels.
type AnthropicModelsResponse struct {
	Object  string           `json:"object,omitempty"`
	Data    []AnthropicModel `json:"data"`
	HasMore bool             `json:"has_more,omitempty"`
	FirstID string           `json:"first_id,omitempty"`
	LastID  string           `json:"last_id,omitempty"`
}

// CreateAnthropicMessage calls POST /v1/messages.
func (c *Client) CreateAnthropicMessage(ctx context.Context, req *AnthropicMessageRequest, opts ...owlvigil.RequestOption) (*AnthropicMessageResponse, *owlvigil.ResponseMeta, error) {
	var out AnthropicMessageResponse
	meta, err := c.http.Do(ctx, http.MethodPost, "/v1/messages", nil, req, &out, opts...)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}

// CreateAnthropicMessageStream calls POST /v1/messages with stream=true.
func (c *Client) CreateAnthropicMessageStream(ctx context.Context, req *AnthropicMessageRequest, opts ...owlvigil.RequestOption) (*Stream, error) {
	if req == nil {
		return nil, errors.New("owlvigil: anthropic message stream request is nil")
	}
	copyReq := *req
	copyReq.Stream = true
	return c.newStream(ctx, http.MethodPost, "/v1/messages", &copyReq, opts...)
}

// ListAnthropicModels calls GET /anthropic/v1/models.
func (c *Client) ListAnthropicModels(ctx context.Context, opts ...owlvigil.RequestOption) (*AnthropicModelsResponse, *owlvigil.ResponseMeta, error) {
	var out AnthropicModelsResponse
	meta, err := c.http.Do(ctx, http.MethodGet, "/anthropic/v1/models", nil, nil, &out, opts...)
	if err != nil {
		return nil, meta, err
	}
	return &out, meta, nil
}
