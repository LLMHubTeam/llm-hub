package ali

import (
	"testing"

	"github.com/QuantumNous/new-api/relay/common"
)

func TestConvertToAliRequest_SizeMapping(t *testing.T) {
	a := &TaskAdaptor{}
	info := &common.RelayInfo{
		ChannelMeta: &common.ChannelMeta{},
	}

	// Test 720p → Resolution = "720P"
	req720 := common.TaskSubmitReq{
		Model:  "wan2.6-t2v",
		Prompt: "test",
		Size:   "720p",
	}
	aliReq, err := a.convertToAliRequest(info, req720)
	if err != nil {
		t.Fatalf("unexpected error for 720p: %v", err)
	}
	if aliReq.Parameters.Resolution != "720P" {
		t.Errorf("expected Resolution=720P, got %q", aliReq.Parameters.Resolution)
	}
	if aliReq.Parameters.Size != "" {
		t.Errorf("expected Size empty when using Resolution, got %q", aliReq.Parameters.Size)
	}

	// Test 1080P → Resolution = "1080P"
	req1080 := common.TaskSubmitReq{
		Model:  "wan2.6-t2v",
		Prompt: "test",
		Size:   "1080P",
	}
	aliReq2, err := a.convertToAliRequest(info, req1080)
	if err != nil {
		t.Fatalf("unexpected error for 1080P: %v", err)
	}
	if aliReq2.Parameters.Resolution != "1080P" {
		t.Errorf("expected Resolution=1080P, got %q", aliReq2.Parameters.Resolution)
	}

	// Test exact pixels still work
	reqExact := common.TaskSubmitReq{
		Model:  "wan2.6-t2v",
		Prompt: "test",
		Size:   "720*1280",
	}
	aliReq3, err := a.convertToAliRequest(info, reqExact)
	if err != nil {
		t.Fatalf("unexpected error for 720*1280: %v", err)
	}
	if aliReq3.Parameters.Size != "720*1280" {
		t.Errorf("expected Size=720*1280, got %q", aliReq3.Parameters.Size)
	}

	// Test invalid size
	reqInvalid := common.TaskSubmitReq{
		Model:  "wan2.6-t2v",
		Prompt: "test",
		Size:   "2k",
	}
	_, err = a.convertToAliRequest(info, reqInvalid)
	if err == nil {
		t.Error("expected error for unsupported size '2k'")
	}
}
