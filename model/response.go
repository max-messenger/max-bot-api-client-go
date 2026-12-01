package model

type SimpleQueryResult struct {
	Message string  `json:"message,omitempty"`
	Success bool    `json:"success"`
	Code    *string `json:"code,omitempty"`
	// TestTrace синтетическое поле тестовой схемы (schema-sync validation).
	TestTrace string `json:"test_trace,omitempty"`
}
