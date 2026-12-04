package main

import (
	"context"
	"testing"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/stretchr/testify/suite"
)

func TestComments(t *testing.T) {
	suite.Run(t, new(testComment))
}

type testComment struct {
	suite.Suite

	httpMW *httpClient
	api    *maxbot.Api
}

func (t *testComment) SetupTest() {
	t.httpMW = newHttpClient()
	api, err := maxbot.NewApi(vBotTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.api = api
}

func (t *testComment) TestComment() {
	ctx := context.Background()
	now := time.Now().String()
	msg := maxbot.NewMessage().
		SetChat(vChannelId).
		SetText(now)

	sendRes, err := t.api.Messages.Send(ctx, msg)
	t.Require().NoError(err)
	t.Require().NotEmpty(sendRes.Message.Body.Mid)

	postId := sendRes.Message.Body.Mid
	commText := "comment to " + now
	comment := maxbot.NewComment(commText)

	res, err := t.api.Comments.Send(ctx, postId, comment)
	t.Require().NoError(err)
	t.Require().NotNil(res)

	resComm, err := t.api.Comments.GetCommentByID(ctx, postId, res.Message.Body.CommentID)
	t.Require().NoError(err)
	t.Require().Equal(resComm.Body.Text, commText)

	commText = "comment to " + time.Now().String()
	comment = maxbot.NewComment(commText)
	qRes, err := t.api.Comments.Edit(ctx, postId, res.Message.Body.CommentID, comment)
	t.Require().NoError(err)
	t.Require().True(qRes.Success)

	resComm, err = t.api.Comments.GetCommentByID(ctx, postId, res.Message.Body.CommentID)
	t.Require().NoError(err)
	t.Require().Equal(resComm.Body.Text, commText)

	dRes, err := t.api.Comments.Delete(ctx, postId, res.Message.Body.CommentID)
	t.Require().NoError(err)
	t.Require().True(dRes.Success)

	qRes, err = t.api.Messages.DeleteMessage(ctx, postId)
	t.Require().NoError(err)
	t.Require().True(qRes.Success)
}
