package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Env struct {
	AppEnv               string
	AnthropicAPIKey      string
	AppBaseURL           string
	LinkedInClientId     string
	LinkedInClientSecret string
	LinkedInRedirectURI  string
}

func Load() (*Env, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	_ = godotenv.Load(filepath.Join(home, ".gopost", ".env"))
	_ = godotenv.Load()

	app_env, err := required_env("APP_ENV")
	if err != nil {
		return nil, err
	}

	anth_api_key, err := required_env("ANTHROPIC_API_KEY")
	if err != nil {
		return nil, err
	}

	app_base_url, err := required_env("APP_BASE_URL")
	if err != nil {
		return nil, err
	}

	linkedin_client_id, err := required_env("LINKEDIN_CLIENT_ID")
	if err != nil {
		return nil, err
	}

	linkedin_client_secret, err := required_env("LINKEDIN_CLIENT_SECRET")
	if err != nil {
		return nil, err
	}

	linkedin_redirect_uri := fmt.Sprintf("%s/callback/linkedin", app_base_url)

	return &Env{
		AppEnv:               app_env,
		AnthropicAPIKey:      anth_api_key,
		AppBaseURL:           app_base_url,
		LinkedInClientId:     linkedin_client_id,
		LinkedInClientSecret: linkedin_client_secret,
		LinkedInRedirectURI:  linkedin_redirect_uri,
	}, nil
}

func required_env(env string) (string, error) {
	val := os.Getenv(env)
	if val == "" {
		return "", fmt.Errorf("can't read %s from the .env file", env)
	}
	return val, nil
}

func getString(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}

	return value
}

func getInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}

	return parsed
}
