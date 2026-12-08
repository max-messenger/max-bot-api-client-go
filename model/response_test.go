package model

import (
	"encoding/json"
	"testing"
)

func TestSimpleQueryResult(tt *testing.T) {
	data := []byte(`{"success":false,"message":"some error","code":"verify.ok","test_service_pat_probe":true}`)

	var res SimpleQueryResult
	if err := json.Unmarshal(data, &res); err != nil {
		tt.Fatalf("unmarshal: %v", err)
	}
	if res.Success {
		tt.Error("success want false, got true")
	}
	if res.Message != "some error" {
		tt.Errorf("message want %q, got %q", "some error", res.Message)
	}
	if res.Code == nil || *res.Code != "verify.ok" {
		tt.Errorf("code want %q, got %v", "verify.ok", res.Code)
	}
	if !res.TestServicePatProbe {
		tt.Error("test_service_pat_probe want true, got false")
	}

	// code может приходить как null
	data = []byte(`{"success":true,"code":null}`)

	res = SimpleQueryResult{}
	if err := json.Unmarshal(data, &res); err != nil {
		tt.Fatalf("unmarshal: %v", err)
	}
	if !res.Success {
		tt.Error("success want true, got false")
	}
	if res.Code != nil {
		tt.Errorf("code want nil, got %q", *res.Code)
	}
}
