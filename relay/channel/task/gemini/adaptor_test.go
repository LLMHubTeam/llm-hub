package gemini

import (
	"math"
	"net/http/httptest"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
)

func newTestContext(req relaycommon.TaskSubmitReq) *gin.Context {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set("task_request", req)
	return c
}

func TestEstimateBilling_DefaultDuration(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt: "test",
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-fast-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-fast-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	if ratios == nil {
		t.Fatal("expected non-nil ratios")
	}
	if ratios["seconds"] != 8 {
		t.Errorf("expected default seconds=8, got %v", ratios["seconds"])
	}
	if ratios["resolution"] != 1.0 {
		t.Errorf("expected resolution=1.0 for default, got %v", ratios["resolution"])
	}
}

func TestEstimateBilling_DurationFromMetadata(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt: "test",
		Metadata: map[string]interface{}{
			"durationSeconds": float64(8),
			"resolution":      "1080p",
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 8 {
		t.Errorf("expected seconds=8 from metadata, got %v", ratios["seconds"])
	}
	// 720p and 1080p should have same price (resolution ratio = 1.0)
	if ratios["resolution"] != 1.0 {
		t.Errorf("720p and 1080p should have resolution ratio 1.0, got %v", ratios["resolution"])
	}
}

func TestEstimateBilling_DurationFromRequest(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt:   "test",
		Duration: 6,
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-fast-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-fast-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 6 {
		t.Errorf("expected seconds=6 from req.Duration, got %v", ratios["seconds"])
	}
}

func TestEstimateBilling_DurationFromSeconds(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt:  "test",
		Seconds: "10",
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-fast-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-fast-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 10 {
		t.Errorf("expected seconds=10 from req.Seconds, got %v", ratios["seconds"])
	}
}

func TestEstimateBilling_4K_FastModel(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt: "test",
		Metadata: map[string]interface{}{
			"durationSeconds": float64(4),
			"resolution":      "4k",
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-fast-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-fast-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 4 {
		t.Errorf("expected seconds=4, got %v", ratios["seconds"])
	}
	// fast: 4K ratio = 2.333333
	expected4K := 2.333333
	if math.Abs(ratios["resolution"]-expected4K) > 0.001 {
		t.Errorf("expected 4k resolution ratio=%.4f, got %.4f", expected4K, ratios["resolution"])
	}
}

func TestEstimateBilling_4K_GenerateModel(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt: "test",
		Metadata: map[string]interface{}{
			"durationSeconds": float64(4),
			"resolution":      "4k",
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	// generate-preview: 4K ratio = 1.5
	expected4K := 1.5
	if math.Abs(ratios["resolution"]-expected4K) > 0.001 {
		t.Errorf("expected 4k resolution ratio=%.4f, got %.4f", expected4K, ratios["resolution"])
	}
}

func TestEstimateBilling_720p_NoExtraRatio(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt: "test",
		Metadata: map[string]interface{}{
			"durationSeconds": float64(8),
			"resolution":      "720p",
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 8 {
		t.Errorf("expected seconds=8, got %v", ratios["seconds"])
	}
	// 720p → resolution ratio = 1.0
	if ratios["resolution"] != 1.0 {
		t.Errorf("expected resolution=1.0 for 720p, got %v", ratios["resolution"])
	}
}

func TestEstimateBilling_SizeFallback(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Prompt:   "test",
		Duration: 4,
		Size:     "4K",
	})
	info := &relaycommon.RelayInfo{OriginModelName: "veo-3.1-fast-generate-preview", ChannelMeta: &relaycommon.ChannelMeta{UpstreamModelName: "veo-3.1-fast-generate-preview"}}

	ratios := a.EstimateBilling(c, info)

	// Size "4K" doesn't match WxH format, so resolution defaults to 720p → ratio 1.0
	// The VeoResolutionRatio only returns >1.0 for "4k" resolution string
	if ratios["seconds"] != 4 {
		t.Errorf("expected seconds=4, got %v", ratios["seconds"])
	}
}
