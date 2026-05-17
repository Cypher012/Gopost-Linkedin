package pageactions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"linkedin-bot/config"
	"linkedin-bot/oauth"
	"linkedin-bot/state"
	"log/slog"
	"net/http"
	"os/exec"
	"runtime"
)

type OAuthSession struct {
	State     string
	AuthURL   string
	ManualURL string
}

func NewOAuthSession(env *config.Env) (*OAuthSession, error) {
	oauthCfg := oauth.NewOauth(env)

	stateBytes := make([]byte, 16)
	if _, err := rand.Read(stateBytes); err != nil {
		return nil, fmt.Errorf("failed to generate state: %w", err)
	}

	authState := hex.EncodeToString(stateBytes)

	return &OAuthSession{
		State:     authState,
		AuthURL:   oauthCfg.LoginURL(authState),
		ManualURL: fmt.Sprintf("%s/login", env.AppBaseURL),
	}, nil
}

func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)

	case "windows":
		cmd = exec.Command(
			"rundll32",
			"url.dll,FileProtocolHandler",
			url,
		)

	case "darwin":
		cmd = exec.Command("open", url)

	default:
		return fmt.Errorf("unsupported platform")
	}

	return cmd.Start()
}

func StartOAuthServer(env *config.Env, logr *slog.Logger, session *OAuthSession) (*state.AuthConfig, error) {
	oauthCfg := oauth.NewOauth(env)
	if session == nil {
		return nil, fmt.Errorf("missing oauth session")
	}

	resultChan := make(chan *oauth.CallbackResult, 1)

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, session.AuthURL, http.StatusFound)
	})
	mux.HandleFunc("GET /callback/linkedin", CallbackHandler(oauthCfg, session.State, logr, resultChan))

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return
		}
	}()

	// if err := openBrowser(session.AuthURL); err != nil {
	// 	return err
	// }

	result := <-resultChan

	if err := server.Shutdown(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to shutdown server: %w", err)
	}

	cfg := &state.AuthConfig{
		AccessToken: result.Token.AccessToken,
		TokenExpiry: result.Token.Expiry,
		LinkedInURN: fmt.Sprintf("urn:li:person:%s", result.UserInfo.Sub),
		Name:        result.UserInfo.Name,
		Email:       result.UserInfo.Email,
	}

	if err := state.SaveAuthConfig(cfg); err != nil {
		return nil, fmt.Errorf("failed to save config: %w", err)
	}

	return cfg, nil
}

func CallbackHandler(
	oauthCfg *oauth.OAuthConfig,
	expectedState string,
	logr *slog.Logger,
	resultChan chan *oauth.CallbackResult,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// verify state matches
		state := r.URL.Query().Get("state")
		if state != expectedState {
			http.Error(w, "invalid state", http.StatusBadRequest)
			return
		}

		code := r.URL.Query().Get("code")
		token, userInfo, err := oauthCfg.CallBack(r.Context(), code)
		if err != nil {
			http.Error(w, "authorization failed", http.StatusInternalServerError)
			return
		}

		// send result back to BpServer
		resultChan <- &oauth.CallbackResult{
			Token:    token,
			UserInfo: userInfo,
		}

		// tell the user they can close the browser
		w.Write([]byte("✅ Authorization successful! You can close this tab."))
	}
}
