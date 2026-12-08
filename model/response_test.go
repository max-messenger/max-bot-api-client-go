package model

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSimpleQueryResultCode(tt *testing.T) {
	var res SimpleQueryResult
	assert.NoError(tt, json.Unmarshal([]byte(`{"success":false,"message":"fail","code":"chat.not.found"}`), &res))
	code := "chat.not.found"
	assert.Equal(tt, SimpleQueryResult{Success: false, Message: "fail", Code: &code}, res)

	res = SimpleQueryResult{}
	assert.NoError(tt, json.Unmarshal([]byte(`{"success":false,"code":null}`), &res))
	assert.Nil(tt, res.Code)
}
