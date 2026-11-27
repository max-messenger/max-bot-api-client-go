package main

import (
	"context"
	"testing"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/stretchr/testify/suite"
)

func TestBots(t *testing.T) {
	suite.Run(t, new(botsTest))
}

type botsTest struct {
	suite.Suite

	httpMW *httpClient
	api    *maxbot.Api
}

func (t *botsTest) SetupTest() {
	t.httpMW = newHttpClient()
	api, err := maxbot.NewApi(botTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.api = api
}

func (t *botsTest) TestBotInfo() {
	ctx := context.Background()
	info, err := t.api.Bots.GetMyInfo(ctx)
	t.Require().NoError(err)
	t.Require().NotEmpty(info.UserID)
	t.Require().NotEmpty(info.Username)

}
