package doubao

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

func TestEstimateBilling_Default(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-1-5-pro-251215",
		Prompt: "test",
	})
	info := &relaycommon.RelayInfo{OriginModelName: "doubao-seedance-1-5-pro-251215"}

	ratios := a.EstimateBilling(c, info)

	if ratios == nil {
		t.Fatal("expected non-nil ratios")
	}
	if ratios["seconds"] != 5 {
		t.Errorf("expected default seconds=5, got %v", ratios["seconds"])
	}
	// Default/480p → no extra ratio
	if len(ratios) != 1 {
		t.Errorf("expected only 'seconds' ratio for default resolution, got %v", ratios)
	}
}

func TestEstimateBilling_480p(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-1-5-pro-251215",
		Prompt: "test",
		Metadata: map[string]interface{}{
			"resolution": "480p",
			"duration":   float64(5),
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "doubao-seedance-1-5-pro-251215"}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 5 {
		t.Errorf("expected seconds=5, got %v", ratios["seconds"])
	}
	// 480p → no extra ratio (base price)
	if len(ratios) != 1 {
		t.Errorf("expected only 'seconds' for 480p, got %v", ratios)
	}
}

func TestEstimateBilling_720p(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-1-5-pro-251215",
		Prompt: "test",
		Metadata: map[string]interface{}{
			"resolution": "720p",
			"duration":   float64(10),
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "doubao-seedance-1-5-pro-251215"}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 10 {
		t.Errorf("expected seconds=10, got %v", ratios["seconds"])
	}
	// 720p: 1.73/0.80 ≈ 2.1625
	expected := 1.73 / 0.80
	if r, ok := ratios["resolution-720p"]; !ok {
		t.Error("expected resolution-720p ratio")
	} else if math.Abs(r-expected) > 0.001 {
		t.Errorf("expected 720p ratio=%.4f, got %.4f", expected, r)
	}
}

func TestEstimateBilling_1080p(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-1-5-pro-251215",
		Prompt: "test",
		Metadata: map[string]interface{}{
			"resolution": "1080p",
			"duration":   float64(5),
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "doubao-seedance-1-5-pro-251215"}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 5 {
		t.Errorf("expected seconds=5, got %v", ratios["seconds"])
	}
	// 1080p: 3.89/0.80 ≈ 4.8625
	expected := 3.89 / 0.80
	if r, ok := ratios["resolution-1080p"]; !ok {
		t.Error("expected resolution-1080p ratio")
	} else if math.Abs(r-expected) > 0.001 {
		t.Errorf("expected 1080p ratio=%.4f, got %.4f", expected, r)
	}
}

func TestEstimateBilling_DurationFromRequest(t *testing.T) {
	a := &TaskAdaptor{}
	c := newTestContext(relaycommon.TaskSubmitReq{
		Model:  "doubao-seedance-1-5-pro-251215",
		Prompt: "test",
		Metadata: map[string]interface{}{
			"duration": float64(8),
		},
	})
	info := &relaycommon.RelayInfo{OriginModelName: "doubao-seedance-1-5-pro-251215"}

	ratios := a.EstimateBilling(c, info)

	if ratios["seconds"] != 10 {
		t.Errorf("expected seconds=10 from metadata duration (billed: ((8+4)/5)*5=10), got %v", ratios["seconds"])
	}
}
