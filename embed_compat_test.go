package chromem

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewEmbeddingFuncAssetFeed(t *testing.T) {
	if baseURLAssetFeed != "https://api.assetfeed.com/api/v1/models" {
		t.Fatal("unexpected base URL:", baseURLAssetFeed)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embeddings" {
			t.Fatal("expected path /embeddings, got", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Fatal("unexpected Authorization header:", r.Header.Get("Authorization"))
		}
		body, _ := io.ReadAll(r.Body)
		var req map[string]string
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatal("unexpected error:", err)
		}
		if req["model"] != embeddingModelAssetFeed || req["input"] != "hello world" {
			t.Fatal("unexpected request body:", string(body))
		}
		_, _ = w.Write([]byte(`{"data":[{"embedding":[3,4]}]}`))
	}))
	defer ts.Close()

	// The constructor's URL is fixed, so exercise the same compat call against the mock server.
	f := NewEmbeddingFuncOpenAICompat(ts.URL, "secret", embeddingModelAssetFeed, nil)
	got, err := f(context.Background(), "hello world")
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
	if len(got) != 2 || got[0] != 0.6 || got[1] != 0.8 {
		t.Fatal("expected normalized [0.6 0.8], got", got)
	}

	if NewEmbeddingFuncAssetFeed("secret") == nil {
		t.Fatal("expected a function")
	}
}
