package main

import (
	"log"
	"os"
	"testing"
)

const (
	envBotTokenAlpha = "BOT_TOKEN_ALPHA"
	envBotTokenBetta = "BOT_TOKEN_BETTA"
)

var (
	botTokenAlpha = os.Getenv(envBotTokenAlpha)
)

func TestMain(m *testing.M) {
	if os.Getenv("E2E_TEST_ENABLED") == "" {
		return
	}

	envs := []string{
		envBotTokenAlpha,
		envBotTokenBetta,
	}

	for _, env := range envs {
		if os.Getenv(env) == "" {
			log.Fatalf("%s environment variable not set", env)
			return
		}
	}

	os.Exit(m.Run())
}
