package main

import (
	"context"
	"testing"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/max-messenger/max-bot-api-client-go/v3/model"
	"github.com/stretchr/testify/suite"
)

func TestSubscriptions(t *testing.T) {
	suite.Run(t, new(testSubscriptions))
}

type testSubscriptions struct {
	suite.Suite

	httpMW *httpClient
	api    *maxbot.Api
}

func (t *testSubscriptions) SetupTest() {
	t.httpMW = newHttpClient()
	api, err := maxbot.NewApi(vBotTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.api = api
}

func (t *testSubscriptions) TestBotInfo() {
	sb := model.Subscription{
		URL:         vBotWebhookUrl,
		UpdateTypes: []string{string(model.UpdateChatTitleChanged)},
	}

	ctx := context.Background()
	info, err := t.api.Subscriptions.GetSubscriptions(ctx)
	t.Require().NoError(err)
	t.Require().Empty(info.Subscriptions)

	res, err := t.api.Subscriptions.Subscribe(ctx, vBotWebhookUrl, vBotWebhookSecret, sb.UpdateTypes)
	t.Require().NoError(err)
	t.Require().True(res.Success)

	info, err = t.api.Subscriptions.GetSubscriptions(ctx)
	t.Require().NoError(err)
	t.Require().NotEmpty(info.Subscriptions)
	t.Require().Len(info.Subscriptions, 1)

	for _, s := range info.Subscriptions {
		t.Require().Equal(s.URL, sb.URL)
		t.Require().Equal(s.UpdateTypes, sb.UpdateTypes)
	}

	res, err = t.api.Subscriptions.Unsubscribe(ctx, vBotWebhookUrl)
	t.Require().NoError(err)
	t.Require().True(res.Success)

	info, err = t.api.Subscriptions.GetSubscriptions(ctx)
	t.Require().NoError(err)
	t.Require().Empty(info.Subscriptions)
}
