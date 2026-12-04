package main

import (
	"context"
	"testing"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/stretchr/testify/suite"
)

func TestMessages(t *testing.T) {
	suite.Run(t, new(testMessage))
}

type testMessage struct {
	suite.Suite

	httpMW *httpClient
	api    *maxbot.Api
}

func (t *testMessage) SetupTest() {
	t.httpMW = newHttpClient()
	api, err := maxbot.NewApi(vBotTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.api = api
}

func (t *testMessage) TestMessage() {
	ctx := context.Background()
	now := time.Now().String()
	msg := maxbot.NewMessage().
		SetChat(vChatId).
		SetText(now)

	sendRes, err := t.api.Messages.Send(ctx, msg)
	t.Require().NoError(err)
	t.Require().NotEmpty(sendRes.Message.Body.Mid)

	mess, err := t.api.Messages.GetMessageByID(ctx, sendRes.Message.Body.Mid)
	t.Require().NoError(err)
	t.Require().Equal(now, mess.Body.Text)

	res, err := t.api.Messages.GetMessages(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().True(len(res.Messages) > 0)

	now = time.Now().String()
	msg.SetText(now)
	qRes, err := t.api.Messages.EditMessage(ctx, sendRes.Message.Body.Mid, msg.MessageBody())
	t.Require().NoError(err)
	t.Require().True(qRes.Success)

	mess, err = t.api.Messages.GetMessageByID(ctx, sendRes.Message.Body.Mid)
	t.Require().NoError(err)
	t.Require().Equal(now, mess.Body.Text)

	qRes, err = t.api.Messages.DeleteMessage(ctx, sendRes.Message.Body.Mid)
	t.Require().NoError(err)
	t.Require().True(qRes.Success)
}
