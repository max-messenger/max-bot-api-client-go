package model

import (
	"encoding/json"
	"testing"
)

func TestSimpleQueryResultCode(t *testing.T) {
	var res SimpleQueryResult
	if err := json.Unmarshal([]byte(`{"success":false,"message":"fail","code":"chat.not.found"}`), &res); err != nil {
		t.Fatal(err)
	}
	if res.Success || res.Message != "fail" || res.Code == nil || *res.Code != "chat.not.found" {
		t.Errorf("unexpected result: %+v", res)
	}

	res = SimpleQueryResult{}
	if err := json.Unmarshal([]byte(`{"success":false,"code":null}`), &res); err != nil {
		t.Fatal(err)
	}
	if res.Code != nil {
		t.Errorf("code want nil, got %q", *res.Code)
	}
}
