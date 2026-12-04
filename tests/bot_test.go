package main

import (
	"context"
	"testing"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/max-messenger/max-bot-api-client-go/v3/model"
	"github.com/stretchr/testify/suite"
)

func TestBots(t *testing.T) {
	suite.Run(t, new(testBots))
}

type testBots struct {
	suite.Suite

	httpMW *httpClient
	api    *maxbot.Api
}

func (t *testBots) SetupTest() {
	t.httpMW = newHttpClient()
	api, err := maxbot.NewApi(vBotTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.api = api
}

func (t *testBots) TestBotInfo() {
	commands := []model.BotCommand{
		{Name: "start", Description: "знакомое сообщение"},
		{Name: "chats", Description: "id групп, где есть бот"},
		{Name: "whoami", Description: "информация о боте"},
	}
	ctx := context.Background()
	info, err := t.api.Bots.GetMyInfo(ctx)
	t.Require().NoError(err)
	t.Require().NotEmpty(info.UserID)
	t.Require().NotEmpty(info.Username)
	t.Require().Equal(info.Commands, commands)

	res, err := t.api.Bots.PatchCommands(ctx, model.BotPatchCommands{Commands: []model.BotCommand{}})
	t.Require().NoError(err)
	t.Require().Empty(res.Commands)

	res, err = t.api.Bots.PatchCommands(ctx, model.BotPatchCommands{Commands: commands})
	t.Require().NoError(err)
	t.Require().Equal(res.Commands, commands)
}
