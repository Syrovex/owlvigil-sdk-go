package gateway_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	owlvigil "github.com/Syrovex/owlvigil-sdk-go"
	"github.com/Syrovex/owlvigil-sdk-go/gateway"
)

func TestClientDefaults(t *testing.T) {
	t.Parallel()

	client := gateway.NewClient()

	if client.BaseURL() != owlvigil.DefaultGatewayBaseURL {
		t.Fatalf("BaseURL = %q, want %q", client.BaseURL(), owlvigil.DefaultGatewayBaseURL)
	}
}

func TestGatewayClientMethods(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		call          func(context.Context, *gateway.Client) error
		expectedPath  string
		expectedAuth  string
		expectedModel string
	}{
		{
			name: "chat completions",
			call: func(ctx context.Context, client *gateway.Client) error {
				_, _, err := client.CreateChatCompletion(ctx, &gateway.ChatCompletionRequest{
					Model:    "gpt-4o-mini",
					Messages: []gateway.Message{{Role: "user", Content: "hi"}},
				})
				return err
			},
			expectedPath:  "/v1/chat/completions",
			expectedAuth:  "Bearer ov_sk_test",
			expectedModel: "gpt-4o-mini",
		},
		{
			name: "responses",
			call: func(ctx context.Context, client *gateway.Client) error {
				_, _, err := client.CreateResponse(ctx, &gateway.ResponseRequest{Model: "gpt-4o-mini", Input: "hi"})
				return err
			},
			expectedPath:  "/v1/responses",
			expectedAuth:  "Bearer ov_sk_test",
			expectedModel: "gpt-4o-mini",
		},
		{
			name: "embeddings",
			call: func(ctx context.Context, client *gateway.Client) error {
				_, _, err := client.CreateEmbeddings(ctx, &gateway.EmbeddingsRequest{Model: "text-embedding-3-small", Input: "hi"})
				return err
			},
			expectedPath:  "/v1/embeddings",
			expectedAuth:  "Bearer ov_sk_test",
			expectedModel: "text-embedding-3-small",
		},
		{
			name: "anthropic message",
			call: func(ctx context.Context, client *gateway.Client) error {
				_, _, err := client.CreateAnthropicMessage(ctx, &gateway.AnthropicMessageRequest{
					Model:    "claude-3-5-sonnet",
					Messages: []gateway.AnthropicMessage{{Role: "user", Content: "hi"}},
				})
				return err
			},
			expectedPath:  "/v1/messages",
			expectedAuth:  "Bearer ov_sk_test",
			expectedModel: "claude-3-5-sonnet",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.expectedPath {
					t.Fatalf("path = %q, want %q", r.URL.Path, tt.expectedPath)
				}
				if got := r.Header.Get("Authorization"); got != tt.expectedAuth {
					t.Fatalf("Authorization = %q", got)
				}
				var payload struct {
					Model string `json:"model"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatalf("decode request: %v", err)
				}
				if payload.Model != tt.expectedModel {
					t.Fatalf("model = %q, want %q", payload.Model, tt.expectedModel)
				}
				_, _ = w.Write([]byte(`{"id":"ok","object":"test","model":"` + payload.Model + `","data":[]}`))
			}))
			defer server.Close()

			client := gateway.NewClient(
				owlvigil.WithBaseURL(server.URL),
				owlvigil.WithAPIKey("ov_sk_test"),
				owlvigil.WithoutRetry(),
			)
			if err := tt.call(context.Background(), client); err != nil {
				t.Fatalf("call returned error: %v", err)
			}
		})
	}
}

func TestListAndGetModels(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"model-a"}]}`))
		case "/v1/models/gpt-4o/mini":
			if got, want := r.RequestURI, "/v1/models/gpt-4o%2Fmini"; got != want {
				t.Errorf("GetModel(%q) RequestURI = %q, want %q", "gpt-4o/mini", got, want)
			}
			_, _ = w.Write([]byte(`{"id":"gpt-4o/mini","object":"model"}`))
		default:
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
	}))
	defer server.Close()

	client := gateway.NewClient(owlvigil.WithBaseURL(server.URL), owlvigil.WithAPIKey("ov_sk_test"))
	models, _, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels returned error: %v", err)
	}
	if len(models.Data) != 1 || models.Data[0].ID != "model-a" {
		t.Fatalf("models = %+v", models)
	}
	model, _, err := client.GetModel(context.Background(), "gpt-4o/mini")
	if err != nil {
		t.Fatalf("GetModel returned error: %v", err)
	}
	if model.ID != "gpt-4o/mini" {
		t.Fatalf("model = %+v", model)
	}
}

func TestModelsOptionsAnthropicAndResponseLifecycle(t *testing.T) {
	t.Parallel()

	var seen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.RequestURI)
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/models":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"openai/gpt-6-luna"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/models/openai/gpt-6-luna":
			_, _ = w.Write([]byte(`{"id":"openai/gpt-6-luna","object":"model","owned_by":"OpenAI"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/anthropic/v1/models":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"openai/gpt-6-luna","type":"model"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/messages":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: message_start\ndata: {\"type\":\"message_start\"}\n\n"))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/responses/resp_1":
			_, _ = w.Write([]byte(`{"id":"resp_1","object":"response","status":"completed"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/responses/resp_1/cancel":
			_, _ = w.Write([]byte(`{"id":"resp_1","object":"response","status":"cancelled"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/responses/resp_1":
			w.WriteHeader(http.StatusOK)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.RequestURI)
		}
	}))
	defer server.Close()

	client := gateway.NewClient(owlvigil.WithBaseURL(server.URL), owlvigil.WithAPIKey("ov_sk_test"), owlvigil.WithoutRetry())
	ctx := context.Background()

	if _, _, err := client.ListModelsWithOptions(ctx, gateway.ModelsOptions{Include: "pricing"}); err != nil {
		t.Fatalf("ListModelsWithOptions: %v", err)
	}
	if _, _, err := client.GetModelWithOptions(ctx, "openai/gpt-6-luna", gateway.ModelsOptions{Include: "pricing"}); err != nil {
		t.Fatalf("GetModelWithOptions: %v", err)
	}
	if res, _, err := client.ListAnthropicModels(ctx); err != nil || len(res.Data) != 1 {
		t.Fatalf("ListAnthropicModels: res=%+v err=%v", res, err)
	}
	stream, err := client.CreateAnthropicMessageStream(ctx, &gateway.AnthropicMessageRequest{
		Model:    "openai/gpt-6-luna",
		Messages: []gateway.AnthropicMessage{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("CreateAnthropicMessageStream: %v", err)
	}
	defer stream.Close()
	if !stream.Next() || stream.Current().Event != "message_start" {
		t.Fatalf("stream event = %+v, err=%v", stream.Current(), stream.Err())
	}
	if resp, _, err := client.GetResponse(ctx, "resp_1"); err != nil || resp.Status != "completed" {
		t.Fatalf("GetResponse: resp=%+v err=%v", resp, err)
	}
	if resp, _, err := client.CancelResponse(ctx, "resp_1"); err != nil || resp.Status != "cancelled" {
		t.Fatalf("CancelResponse: resp=%+v err=%v", resp, err)
	}
	if _, err := client.DeleteResponse(ctx, "resp_1"); err != nil {
		t.Fatalf("DeleteResponse: %v", err)
	}

	want := []string{
		"GET /v1/models?include=pricing",
		"GET /v1/models/openai%2Fgpt-6-luna?include=pricing",
		"GET /anthropic/v1/models",
		"POST /v1/messages",
		"GET /v1/responses/resp_1",
		"POST /v1/responses/resp_1/cancel",
		"DELETE /v1/responses/resp_1",
	}
	if len(seen) != len(want) {
		t.Fatalf("seen=%v, want=%v", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("seen[%d]=%q, want %q", i, seen[i], want[i])
		}
	}
}
