package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/opencode-ai/opencode/internal/config"
	"github.com/opencode-ai/opencode/internal/llm/models"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/pubsub"
)

var ErrProviderNotConfigured = errors.New("no LLM provider configured")

const providerSetupHint = "configure a provider API key or GITHUB_TOKEN and restart OpenCode"

func ProviderConfigError(cause error) error {
	if cause == nil {
		return fmt.Errorf("%w: %s", ErrProviderNotConfigured, providerSetupHint)
	}

	return fmt.Errorf("%w: %s: %v", ErrProviderNotConfigured, providerSetupHint, cause)
}

type unconfiguredAgent struct {
	*pubsub.Broker[AgentEvent]
	cause error
}

func NewUnconfiguredAgent(cause error) Service {
	return &unconfiguredAgent{
		Broker: pubsub.NewBroker[AgentEvent](),
		cause:  cause,
	}
}

func (a *unconfiguredAgent) Model() models.Model {
	cfg := config.Get()
	if cfg != nil {
		if agentCfg, ok := cfg.Agents[config.AgentCoder]; ok {
			if model, ok := models.SupportedModels[agentCfg.Model]; ok {
				return model
			}
		}
	}

	return models.Model{Name: "Provider not configured"}
}

func (a *unconfiguredAgent) Run(context.Context, string, string, ...message.Attachment) (<-chan AgentEvent, error) {
	return nil, ProviderConfigError(a.cause)
}

func (a *unconfiguredAgent) Cancel(string) {}

func (a *unconfiguredAgent) IsSessionBusy(string) bool {
	return false
}

func (a *unconfiguredAgent) IsBusy() bool {
	return false
}

func (a *unconfiguredAgent) Update(config.AgentName, models.ModelID) (models.Model, error) {
	return models.Model{}, ProviderConfigError(a.cause)
}

func (a *unconfiguredAgent) Summarize(context.Context, string) error {
	return ProviderConfigError(a.cause)
}
