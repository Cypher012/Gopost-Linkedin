package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"linkedin-bot/config"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/linkedin"
)

type OAuthConfig struct {
	*oauth2.Config
}

type UserInfo struct {
	Sub     string `json:"sub"` // this is your LinkedIn URN
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture string `json:"picture"`
}

type CallbackResult struct {
	Token    *oauth2.Token
	UserInfo *UserInfo
}

var oauthConfig = &oauth2.Config{
	Scopes: []string{
		"openid",
		"profile",
		"email",
		"w_member_social",
	},
	Endpoint: linkedin.Endpoint,
}

func NewOauth(env *config.Env) *OAuthConfig {
	oauthConfig.ClientID = env.LinkedInClientId
	oauthConfig.ClientSecret = env.LinkedInClientSecret
	oauthConfig.RedirectURL = env.LinkedInRedirectURI
	return &OAuthConfig{oauthConfig}
}

func (oauth OAuthConfig) LoginURL(state string) string {
	return oauth.AuthCodeURL(state)
}

func (oauth OAuthConfig) CallBack(ctx context.Context, code string) (*oauth2.Token, *UserInfo, error) {
	token, err := oauth.Exchange(ctx, code)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to exchange token: %w", err)
	}

	client := oauth.Client(ctx, token)
	resp, err := client.Get("https://api.linkedin.com/v2/userinfo")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	var userInfo UserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return token, &userInfo, nil
}
