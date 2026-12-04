package main

import (
	"context"
	"log"
	"testing"
	"time"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/max-messenger/max-bot-api-client-go/v3/model"
	"github.com/stretchr/testify/suite"
)

func TestChats(t *testing.T) {
	suite.Run(t, new(testChats))
}

type testChats struct {
	suite.Suite

	httpMW *httpClient
	alpha  *maxbot.Api
	betta  *maxbot.Api
}

func (t *testChats) SetupTest() {
	t.httpMW = newHttpClient()
	alpha, err := maxbot.NewApi(vBotTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	betta, err := maxbot.NewApi(vBotTokenBetta, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.alpha = alpha
	t.betta = betta
}

func (t *testChats) TestGetSetChats() {
	ctx := context.Background()

	// check base
	resChat, err := t.alpha.Chats.GetChat(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Equal(resChat.ChatID, vChatId)
	t.Require().Equal(resChat.Type, model.ChatTypeChat)
	t.Require().Equal(resChat.Status, model.ChatStatusActive)
	t.Require().True(resChat.ParticipantsCount > 1)
	t.Require().NotEmpty(resChat.Participants)
	t.Require().Equal(resChat.Title, vChatTitle)

	// change and check
	now := time.Now().String()
	pathChat := model.ChatPatch{
		Title: now,
	}
	resChat, err = t.alpha.Chats.EditChat(ctx, vChatId, pathChat)
	t.Require().NoError(err)
	t.Require().Equal(resChat.Title, now)

	resChat, err = t.alpha.Chats.GetChat(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Equal(resChat.Title, now)

	// back
	pathChat.Title = vChatTitle
	_, err = t.alpha.Chats.EditChat(ctx, vChatId, pathChat)
	t.Require().NoError(err)

	resChat, err = t.alpha.Chats.GetChat(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Equal(resChat.Title, vChatTitle)
}

func (t *testChats) TestSendAction() {
	ctx := context.Background()

	var err error
	var res model.SimpleQueryResult
	actions := []model.SenderAction{
		model.ActionTypingOn,
		model.ActionSendingPhoto,
		model.ActionSendingVideo,
		model.ActionSendingAudio,
		model.ActionSendingFile,
		model.ActionMarkSeen,
	}
	for _, s := range actions {
		time.Sleep(time.Second)
		res, err = t.alpha.Chats.SendAction(ctx, vChatId, s)
		t.Require().NoError(err)
		t.Require().True(res.Success)
	}
}

func (t *testChats) TestPinMessage() {
	ctx := context.Background()

	res, err := t.alpha.Chats.GetPinnedMessage(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Empty(res.Message.Body.Text)
	t.Require().Empty(res.Message.Body.Mid)

	now := time.Now().String()
	msg := maxbot.NewMessage().
		SetText(now).
		SetChat(vChatId)
	sendRes, err := t.alpha.Messages.Send(ctx, msg)
	t.Require().NoError(err)
	t.Require().NotEmpty(sendRes.Message.Body.Mid)

	queryRes, err := t.alpha.Chats.PinMessage(ctx, vChatId, sendRes.Message.Body.Mid, true)
	t.Require().NoError(err)
	t.Require().True(queryRes.Success)

	res, err = t.alpha.Chats.GetPinnedMessage(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Equal(res.Message.Body.Text, now)
	t.Require().Equal(res.Message.Body.Mid, sendRes.Message.Body.Mid)

	queryRes, err = t.alpha.Chats.UnpinMessage(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().True(queryRes.Success)

	res, err = t.alpha.Chats.GetPinnedMessage(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Empty(res.Message.Body.Text)
	t.Require().Empty(res.Message.Body.Mid)

	queryRes, err = t.alpha.Messages.DeleteMessage(ctx, sendRes.Message.Body.Mid)
	t.Require().NoError(err)
	t.Require().True(queryRes.Success)
}

func (t *testChats) TestChatGroupMembersAdmins() {
	ctx := context.Background()

	member, err := t.betta.Chats.GetMembership(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().NotEmpty(member.Username)
	t.Require().NotEmpty(member.UserID)

	// Все пользователи
	mRes, err := t.alpha.Chats.GetMembers(ctx, vChatId, 0, 0, nil)
	t.Require().NoError(err)
	log.Printf("chat group members count: %d", len(mRes.Members))
	t.Require().True(len(mRes.Members) > 3)
	memCount := len(mRes.Members)

	// Покидаем чат
	qRes, err := t.betta.Chats.LeaveChat(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().True(qRes.Success)

	// Больше не в чате
	_, err = t.betta.Chats.GetMembership(ctx, vChatId)
	t.Require().NotNil(err)
	t.Require().EqualError(err, "chat.denied : Bot is not a chat member")

	// Сверка изменений
	mRes, err = t.alpha.Chats.GetMembers(ctx, vChatId, 0, 0, nil)
	t.Require().NoError(err)
	t.Require().Equal(len(mRes.Members), memCount-1)

	// Возвращение обратно
	mrRes, err := t.alpha.Chats.AddMembers(ctx, vChatId, []int64{member.UserID})
	t.Require().NoError(err)
	t.Require().True(mrRes.Success)

	// Сверка изменений
	mRes, err = t.alpha.Chats.GetMembers(ctx, vChatId, 0, 0, nil)
	t.Require().NoError(err)
	t.Require().Equal(len(mRes.Members), memCount)

	// Удаление одного
	sRes, err := t.alpha.Chats.RemoveMember(ctx, vChatId, member.UserID, false)
	t.Require().NoError(err)
	t.Require().True(sRes.Success)

	// Сверка изменений
	mRes, err = t.alpha.Chats.GetMembers(ctx, vChatId, 0, 0, nil)
	t.Require().NoError(err)
	t.Require().Equal(len(mRes.Members), memCount-1)

	// Возвращение обратно
	mrRes, err = t.alpha.Chats.AddMembers(ctx, vChatId, []int64{member.UserID})
	t.Require().NoError(err)
	t.Require().True(mrRes.Success)

	// Сверка изменений
	mRes, err = t.alpha.Chats.GetMembers(ctx, vChatId, 0, 0, nil)
	t.Require().NoError(err)
	t.Require().Equal(len(mRes.Members), memCount)

	mRes, err = t.alpha.Chats.GetAdmins(ctx, vChatId)
	t.Require().NoError(err)
	t.Require().Equal(len(mRes.Members), memCount-1)
}
