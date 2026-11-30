package main

import (
	"bytes"
	"crypto/tls"
	"io"
	"log"
	"net/http"
	"os"
	"testing"
	"time"
)

const (
	envBotTokenAlpha = "BOT_TOKEN_ALPHA"
	envBotTokenBetta = "BOT_TOKEN_BETTA"
	envWebhookURL    = "FOR_TEST_WEBHOOK_URL"
	envWebhookSecret = "FOR_TEST_WEBHOOK_SECRET"
)

var (
	botTokenAlpha    = os.Getenv(envBotTokenAlpha)
	botWebhookUrl    = os.Getenv(envWebhookURL)
	botWebhookSecret = os.Getenv(envWebhookSecret)
)

func TestMain(m *testing.M) {
	if os.Getenv("E2E_TEST_ENABLED") == "" {
		return
	}

	envs := []string{
		envBotTokenAlpha,
		//envBotTokenBetta,
		envWebhookURL,
		envWebhookSecret,
	}

	for _, env := range envs {
		if os.Getenv(env) == "" {
			log.Fatalf("%s environment variable not set", env)
			return
		}
	}

	os.Exit(m.Run())
}

type httpClient struct {
	client *http.Client
}

func newHttpClient() *httpClient {
	return &httpClient{
		client: &http.Client{
			Timeout: time.Second * 30,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
	}
}

func (c *httpClient) Do(req *http.Request) (*http.Response, error) {
	log.Printf("request: %s %s://%s%s", req.Method, req.URL.Scheme, req.URL.Host, req.URL.Path)
	response, err := c.client.Do(req)
	if err != nil {
		log.Printf("request error: %s", err)

		return nil, err
	}

	bodyBytes, _ := io.ReadAll(response.Body)
	response.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	log.Printf("response: %s %d", response.Status, response.StatusCode)

	return response, nil
}
