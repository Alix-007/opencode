package app

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "github.com/ncruces/go-sqlite3/driver"
	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/agent"
)

func TestNewFallsBackToUnconfiguredAgentWithoutProvider(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	t.Setenv("LOCALAPPDATA", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	for _, key := range []string{
		"ANTHROPIC_API_KEY",
		"OPENAI_API_KEY",
		"GEMINI_API_KEY",
		"GROQ_API_KEY",
		"OPENROUTER_API_KEY",
		"XAI_API_KEY",
		"AZURE_OPENAI_API_KEY",
		"AZURE_OPENAI_ENDPOINT",
		"AWS_ACCESS_KEY_ID",
		"AWS_SECRET_ACCESS_KEY",
		"AWS_PROFILE",
		"AWS_DEFAULT_PROFILE",
		"AWS_REGION",
		"AWS_DEFAULT_REGION",
		"AWS_CONTAINER_CREDENTIALS_RELATIVE_URI",
		"AWS_CONTAINER_CREDENTIALS_FULL_URI",
		"VERTEXAI_PROJECT",
		"VERTEXAI_LOCATION",
		"GOOGLE_CLOUD_PROJECT",
		"GOOGLE_CLOUD_REGION",
		"GOOGLE_CLOUD_LOCATION",
		"GITHUB_TOKEN",
		"LOCAL_ENDPOINT",
	} {
		t.Setenv(key, "")
	}

	cfg, err := config.Load(tmpDir, false)
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	cfg.Data.Directory = filepath.Join(tmpDir, ".opencode")

	conn, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer conn.Close()

	app, err := New(context.Background(), conn)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = app.CoderAgent.Run(context.Background(), "session-1", "hello")
	if !errors.Is(err, agent.ErrProviderNotConfigured) {
		t.Fatalf("Run() error = %v, want ErrProviderNotConfigured", err)
	}

	err = app.RunNonInteractive(context.Background(), "hello", "text", true)
	if !errors.Is(err, agent.ErrProviderNotConfigured) {
		t.Fatalf("RunNonInteractive() error = %v, want ErrProviderNotConfigured", err)
	}
}
