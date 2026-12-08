package model

type SimpleQueryResult struct {
	Message string `json:"message,omitempty"`
	Success bool   `json:"success"`
	// Code — код ошибки. В ответах с success=false может отсутствовать (null).
	Code *string `json:"code,omitempty"`
	// TestServicePatProbe — TEST ONLY synthetic field for the schema-sync publishing check.
	TestServicePatProbe bool `json:"test_service_pat_probe,omitempty"`
}
