package ali

import (
	"math"
	"testing"
)

func TestProcessAliOtherRatios_Wan26T2V_720P(t *testing.T) {
	req := &AliVideoRequest{
		Model:      "wan2.6-t2v",
		Parameters: &AliVideoParameters{Size: "1280*720"},
	}

	ratios, err := ProcessAliOtherRatios(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 720P → base ratio 1.0
	expectedKey := "resolution-720P"
	if r, ok := ratios[expectedKey]; !ok {
		t.Logf("ratios: %v", ratios)
		// 720P is base, ratio=1.0 is acceptable as either present with 1.0 or absent
	} else if math.Abs(r-1.0) > 0.001 {
		t.Errorf("expected 720P ratio=1.0, got %.4f", r)
	}
}

func TestProcessAliOtherRatios_Wan26T2V_1080P(t *testing.T) {
	req := &AliVideoRequest{
		Model:      "wan2.6-t2v",
		Parameters: &AliVideoParameters{Resolution: "1080P"},
	}

	ratios, err := ProcessAliOtherRatios(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 1080P: 1.0/0.6 ≈ 1.6667
	expectedKey := "resolution-1080P"
	expected := 1.0 / 0.6
	if r, ok := ratios[expectedKey]; !ok {
		t.Errorf("expected %s ratio, got ratios: %v", expectedKey, ratios)
	} else if math.Abs(r-expected) > 0.001 {
		t.Errorf("expected 1080P ratio=%.4f, got %.4f", expected, r)
	}
}

func TestProcessAliOtherRatios_Wan26T2V_480P_NoMatch(t *testing.T) {
	req := &AliVideoRequest{
		Model:      "wan2.6-t2v",
		Parameters: &AliVideoParameters{Size: "832*480"},
	}

	ratios, err := ProcessAliOtherRatios(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// wan2.6-t2v has no 480P entry, so no resolution ratio should be set
	if len(ratios) != 0 {
		t.Errorf("expected no ratios for wan2.6-t2v at 480P, got %v", ratios)
	}
}

func TestProcessAliOtherRatios_Wan26I2V_1080P(t *testing.T) {
	// verify existing wan2.6-i2v still works correctly
	req := &AliVideoRequest{
		Model:      "wan2.6-i2v",
		Parameters: &AliVideoParameters{Resolution: "1080P"},
	}

	ratios, err := ProcessAliOtherRatios(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedKey := "resolution-1080P"
	expected := 1.0 / 0.6
	if r, ok := ratios[expectedKey]; !ok {
		t.Errorf("expected %s ratio for wan2.6-i2v, got ratios: %v", expectedKey, ratios)
	} else if math.Abs(r-expected) > 0.001 {
		t.Errorf("expected 1080P ratio=%.4f, got %.4f", expected, r)
	}
}
