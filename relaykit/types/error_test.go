package types

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewErrorUsesLLMHubErrorType(t *testing.T) {
	err := NewError(errors.New("request failed"), ErrorCodeInvalidRequest)

	require.Equal(t, ErrorType("llm_hub_error"), err.GetErrorType())
	require.Equal(t, "llm_hub_error", err.ToOpenAIError().Type)
	require.Equal(t, "llm_hub_error", err.ToClaudeError().Type)
}
