package main

import (
	"context"
	"testing"

	maxbot "github.com/max-messenger/max-bot-api-client-go/v3"
	"github.com/max-messenger/max-bot-api-client-go/v3/model"
	"github.com/stretchr/testify/suite"
)

func TestUpload(t *testing.T) {
	suite.Run(t, new(testUpload))
}

type testUpload struct {
	suite.Suite

	httpMW *httpClient
	api    *maxbot.Api
}

func (t *testUpload) SetupTest() {
	t.httpMW = newHttpClient()
	api, err := maxbot.NewApi(vBotTokenAlpha, maxbot.WithHTTPClient(t.httpMW))
	t.Require().NoError(err)

	t.api = api
}

func (t *testUpload) TestUpload() {
	ctx := context.Background()
	f, err := uploadStore.Open("upload/logo.png")
	t.Require().NoError(err)
	defer func() { _ = f.Close() }()

	fInfo, err := f.Stat()
	t.Require().NoError(err)

	token, err := t.api.Upload.Upload(ctx, model.UploadImage, f, fInfo.Name(), fInfo.Size())
	t.Require().NoError(err)
	t.Require().NotEmpty(token)
}
