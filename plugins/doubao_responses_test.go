package plugins_test

import (
	"testing"

	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDoubaoResponsesProtocol(t *testing.T) {
	testVideoResponsesProtocol(t, videoResponsesTestCase{
		pluginKey: "doubao",
		model:     "doubao-seedance-2-0-260128",
		requestBody: map[string]any{
			"model": "doubao-seedance-2-0-260128",
			"input": []any{map[string]any{"role": "user", "content": []any{
				map[string]any{"type": "input_text", "text": "a running fox"},
				map[string]any{"type": "input_image", "image_url": "https://cdn.example/frame.png"},
			}}},
			"seconds": 6,
			"size":    "1920x1080",
		},
		wantAction: "image_to_video",
		wantRequest: map[string]any{
			"model":   "doubao-seedance-2-0-260128",
			"prompt":  "a running fox",
			"images":  []any{"https://cdn.example/frame.png"},
			"seconds": float64(6),
			"metadata": map[string]any{
				"resolution": "1080p",
			},
		},
		wantUsageKeys:  []string{"resolution", "tokens", "video_input"},
		wantVendorName: "doubao",
	})
}

func TestDoubaoModelUsageSchemaOverrides(t *testing.T) {
	generation := jsplugin.DefaultRegistry.Generation()
	require.NotNil(t, generation)

	// Base/full model (doubao-seedance-2-0-260128) has 4k
	schema20 := generation.GetUsageSchemaForModel("doubao-seedance-2-0-260128")
	require.NotNil(t, schema20)
	assert.Equal(t, []string{"480p", "720p", "1080p", "4k"}, schema20["resolution"].Enum)

	// Doubao-Seedance-2.5 supports up to 1080p (no 4k)
	schema25 := generation.GetUsageSchemaForModel("doubao-seedance-2-5-260628")
	require.NotNil(t, schema25)
	assert.Equal(t, []string{"480p", "720p", "1080p"}, schema25["resolution"].Enum)
	assert.NotContains(t, schema25["resolution"].Enum, "4k")

	// Doubao-Seedance-2.0-fast supports up to 720p (no 1080p, no 4k)
	schemaFast := generation.GetUsageSchemaForModel("doubao-seedance-2-0-fast-260128")
	require.NotNil(t, schemaFast)
	assert.Equal(t, []string{"480p", "720p"}, schemaFast["resolution"].Enum)
	assert.NotContains(t, schemaFast["resolution"].Enum, "1080p")
	assert.NotContains(t, schemaFast["resolution"].Enum, "4k")

	// Doubao-Seedance-2.0-mini supports up to 720p (no 1080p, no 4k)
	schemaMini := generation.GetUsageSchemaForModel("doubao-seedance-2-0-mini-260615")
	require.NotNil(t, schemaMini)
	assert.Equal(t, []string{"480p", "720p"}, schemaMini["resolution"].Enum)
	assert.NotContains(t, schemaMini["resolution"].Enum, "1080p")
	assert.NotContains(t, schemaMini["resolution"].Enum, "4k")
}
