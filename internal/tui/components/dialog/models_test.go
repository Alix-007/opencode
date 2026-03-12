package dialog

import (
	"strings"
	"testing"

	"github.com/opencode-ai/opencode/internal/config"
)

func TestModelDialogShowsProviderSetupHintWithoutProviders(t *testing.T) {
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

	if _, err := config.Load(tmpDir, false); err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}

	dialog := &modelDialogCmp{}
	dialog.setupModels()
	view := dialog.View()

	if !strings.Contains(view, "No LLM provider is configured yet.") {
		t.Fatalf("View() = %q, want provider setup hint", view)
	}
}
