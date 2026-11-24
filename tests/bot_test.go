package main

import (
	"testing"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"github.com/stretchr/testify/suite"
)

func TestBots(t *testing.T) {
	suite.Run(t, new(botsTest))
}

type botsTest struct {
	suite.Suite

	api *maxbot.Api
}

func (t *botsTest) SetupTest() {
	api, err := maxbot.NewApi(botTokenAlpha)
	t.Require().NoError(err)

	t.api = api
}

func (t *botsTest) TestBotInfo() {
	
}
