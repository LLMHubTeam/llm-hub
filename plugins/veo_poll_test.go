package plugins_test

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	builtinplugins "github.com/QuantumNous/new-api/plugins"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// [LLM Hub BEGIN: 识别 Google RAI 媒体安全拦截并触发任务失败测试] -- LLM Hub

// TestVeoParseTaskResultRAIFilter verifies that a completed operation whose
// response carries raiMediaFilteredCount > 0 is treated as FAILURE and that
// the failure reason is taken from raiMediaFilteredReasons when present, or
// falls back to a default message when the slice is absent/empty.
func TestVeoParseTaskResultRAIFilter(t *testing.T) {
	cases := []struct {
		name       string
		body       map[string]any
		wantStatus string
		wantReason string
	}{
		{
			name: "RAI filtered with reasons",
			body: map[string]any{
				"name": "operations/abc",
				"done": true,
				"response": map[string]any{
					"raiMediaFilteredCount":   1,
					"raiMediaFilteredReasons": []any{"SAFETY_VIOLENCE"},
				},
			},
			wantStatus: "FAILURE",
			wantReason: "SAFETY_VIOLENCE",
		},
		{
			name: "RAI filtered without reasons",
			body: map[string]any{
				"name": "operations/abc",
				"done": true,
				"response": map[string]any{
					"raiMediaFilteredCount": 2,
				},
			},
			wantStatus: "FAILURE",
			wantReason: "videos were filtered out due to Google's Responsible AI practices",
		},
		{
			name: "RAI filtered with empty reasons slice",
			body: map[string]any{
				"name": "operations/abc",
				"done": true,
				"response": map[string]any{
					"raiMediaFilteredCount":   1,
					"raiMediaFilteredReasons": []any{},
				},
			},
			wantStatus: "FAILURE",
			wantReason: "videos were filtered out due to Google's Responsible AI practices",
		},
	}
	for _, key := range []string{"google", "vertex-ai"} {
		source, err := builtinplugins.Source(key)
		require.NoError(t, err)
		plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: key})
		require.NoError(t, err)
		for _, tc := range cases {
			t.Run(key+"/"+tc.name, func(t *testing.T) {
				value, err := plugin.Engine.Call(t.Context(), "parseTaskResult", map[string]any{}, tc.body)
				require.NoError(t, err)
				encoded, err := common.Marshal(value)
				require.NoError(t, err)
				var result map[string]any
				require.NoError(t, common.Unmarshal(encoded, &result))
				assert.Equal(t, tc.wantStatus, result["status"])
				assert.Equal(t, tc.wantReason, result["reason"])
			})
		}
	}
}

// TestVeoParseSubmitResponseRAIFilter verifies that an immediate response
// (done=true in the submit reply) with raiMediaFilteredCount > 0 is surfaced
// as an immediate FAILURE rather than a SUCCESS with an empty video URL.
func TestVeoParseSubmitResponseRAIFilter(t *testing.T) {
	cases := []struct {
		name       string
		body       map[string]any
		wantStatus string
		wantReason string
	}{
		{
			name: "immediate RAI filter with reason",
			body: map[string]any{
				"name": "operations/xyz",
				"done": true,
				"response": map[string]any{
					"raiMediaFilteredCount":   1,
					"raiMediaFilteredReasons": []any{"SAFETY_SEXUAL"},
				},
			},
			wantStatus: "FAILURE",
			wantReason: "SAFETY_SEXUAL",
		},
		{
			name: "immediate RAI filter without reason",
			body: map[string]any{
				"name": "operations/xyz",
				"done": true,
				"response": map[string]any{
					"raiMediaFilteredCount": 1,
				},
			},
			wantStatus: "FAILURE",
			wantReason: "videos were filtered out due to Google's Responsible AI practices",
		},
	}
	// parseSubmitResponse is only implemented in the google plugin
	source, err := builtinplugins.Source("google")
	require.NoError(t, err)
	plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: "google"})
	require.NoError(t, err)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := map[string]any{"body": tc.body}
			value, err := plugin.Engine.Call(t.Context(), "parseSubmitResponse", map[string]any{}, resp)
			require.NoError(t, err)
			encoded, err := common.Marshal(value)
			require.NoError(t, err)
			var result map[string]any
			require.NoError(t, common.Unmarshal(encoded, &result))
			immediate, ok := result["immediate"].(map[string]any)
			require.True(t, ok, "expected immediate field in result")
			assert.Equal(t, tc.wantStatus, immediate["status"])
			assert.Equal(t, tc.wantReason, immediate["reason"])
		})
	}
}

// [LLM Hub END: 识别 Google RAI 媒体安全拦截并触发任务失败测试] -- LLM Hub

// Google long-running operations serialize proto3 defaults by omission: a
// still-running operation has no `done` key at all. Treating that as
// unrecognized would count every normal poll as a failure and fail the task
// at the poll-failure threshold while the video is still rendering.
func TestVeoParseTaskResultTreatsMissingDoneAsInProgress(t *testing.T) {
	cases := []struct {
		name       string
		body       map[string]any
		wantStatus string
	}{
		{
			name:       "running operation omits done",
			body:       map[string]any{"name": "operations/abc", "metadata": map[string]any{"@type": "x"}},
			wantStatus: "IN_PROGRESS",
		},
		{
			name:       "explicit done false",
			body:       map[string]any{"name": "operations/abc", "done": false},
			wantStatus: "IN_PROGRESS",
		},
		{
			name:       "body without operation name is unrecognized",
			body:       map[string]any{"foo": "bar"},
			wantStatus: "UNKNOWN",
		},
		{
			name:       "operation error is failure",
			body:       map[string]any{"name": "operations/abc", "done": true, "error": map[string]any{"message": "quota exceeded"}},
			wantStatus: "FAILURE",
		},
	}
	for _, key := range []string{"google", "vertex-ai"} {
		source, err := builtinplugins.Source(key)
		require.NoError(t, err)
		plugin, err := jsplugin.NewRegistry().RegisterFactory(source, jsplugin.Options{Key: key})
		require.NoError(t, err)
		for _, tc := range cases {
			t.Run(key+"/"+tc.name, func(t *testing.T) {
				value, err := plugin.Engine.Call(t.Context(), "parseTaskResult", map[string]any{}, tc.body)
				require.NoError(t, err)
				encoded, err := common.Marshal(value)
				require.NoError(t, err)
				var result map[string]any
				require.NoError(t, common.Unmarshal(encoded, &result))
				assert.Equal(t, tc.wantStatus, result["status"])
			})
		}
	}
}
