package pages

import (
	"fmt"
	"linkedin-bot/config"
	"linkedin-bot/pageactions"
	"log/slog"
	"os/exec"
	"runtime"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func BuildWelcomeScreen(app *tview.Application, router *tview.Pages, env *config.Env, logr *slog.Logger) tview.Primitive {
	action := buildWelcomeAction()
	card := buildWelcomeCard(buildWelcomeHeader(), buildWelcomeBody(), action)
	layout := centeredPage(card)

	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			startOAuthFlow(app, router, env, logr, action)
			return nil
		}
		return event
	})

	return layout
}

func buildWelcomeHeader() *tview.Flex {
	headerText := tview.NewTextView().
		SetText(diamond + "  GOPOST").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(brandColor)

	descriptionText := tview.NewTextView().
		SetText("turn code changes into polished linkedin posts").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(mutedColor)

	headerBox := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(headerText, 1, 0, false).
		AddItem(descriptionText, 1, 0, false).
		AddItem(nil, 1, 0, false)
	headerBox.SetBorder(true).
		SetBorderColor(brandColor).
		SetTitle(" welcome ").
		SetTitleColor(brandColor).
		SetTitleAlign(tview.AlignCenter).
		SetBorderPadding(0, 0, 2, 2)

	return headerBox
}

func buildWelcomeBody() *tview.TextView {
	p := `Welcome. Looks like your first time here.

Gopost helps turn your code into a short, useful LinkedIn update.
It can read the diff, help frame the story, and keep the post focused.

Connect your LinkedIn account first, then we can draft your first post.`

	text := tview.NewTextView().
		SetText(p).
		SetTextAlign(tview.AlignLeft).
		SetTextColor(bodyColor)
	text.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" next step ").
		SetTitleColor(mutedColor).
		SetTitleAlign(tview.AlignLeft).
		SetBorderPadding(1, 1, 2, 2)

	return text
}

func buildWelcomeAction() *tview.TextView {
	return tview.NewTextView().
		SetText("Press Enter to open your browser  •  Press Esc to quit").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func buildWelcomeCard(header, body, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 3, 0, false).
		AddItem(header, 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(body, 9, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(action, 1, 0, false)
}

func startOAuthFlow(app *tview.Application, router *tview.Pages, env *config.Env, logr *slog.Logger, action *tview.TextView) {
	session, err := pageactions.NewOAuthSession(env)
	if err != nil {
		action.SetText("Could not start LinkedIn login. Press Enter to try again.")
		return
	}

	SetOAuthManualURL(session.ManualURL)
	router.SwitchToPage("oauth-waiting")

	go func() {
		cfg, err := pageactions.StartOAuthServer(env, logr, session)
		app.QueueUpdateDraw(func() {
			if err != nil {
				action.SetText("Could not complete LinkedIn login. Press Enter to try again.")
				router.SwitchToPage("welcome")
				return
			}

			SetAuthSuccessConfig(cfg)
			router.SwitchToPage("auth-success")
		})
	}()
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
