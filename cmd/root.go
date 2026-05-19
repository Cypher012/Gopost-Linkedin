package cmd

import (
	"linkedin-bot/config"
	pageviews "linkedin-bot/pages"
	"linkedin-bot/state"
	"log/slog"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var filePath string

var (
	app   *tview.Application
	pages *tview.Pages
)

type visibleStartPage struct {
	welcomeVisible bool
	selectSeries   bool
}

func TviewCli(env *config.Env, logr *slog.Logger) error {
	app = tview.NewApplication()
	pages = tview.NewPages()
	appState := &state.AppState{}

	visibleScreen := visibleStartPage{}
	visibleScreen.welcomeVisible = true
	visibleScreen.selectSeries = false

	if state.AuthConfigExists() {
		visibleScreen.selectSeries = true
		visibleScreen.welcomeVisible = false
	}

	welcomeScreen := pageviews.BuildWelcomeScreen(app, pages, env, logr)
	oauthWaitingScreen := pageviews.BuildOAuthWaitingScreen(pages)
	authSuccessScreen := pageviews.BuildAuthSuccessScreen(pages)
	createSeriesScreen := pageviews.BuildCreateSeriesScreen(app, pages)
	selectSeriesScreen := pageviews.BuildSelectSeriesScreen(app, pages, appState)
	selectProjectScreen := pageviews.BuildSelectProjectScreen(app, pages, appState)
	searchProjectScreen := pageviews.BuildSearchProjectScreen(app, pages, appState)
	analyzingProjectScreen := pageviews.BuildAnalyzingProjectScreen(pages, appState)
	generatingScreen := pageviews.BuildGeneratingScreen(app, pages, env, appState)
	selectScreenshotsScreen := pageviews.BuildSelectScreenshotsScreen(app, pages, appState)
	publishConfirmScreen := pageviews.BuildPublishConfirmScreen(pages, appState)
	publishingScreen := pageviews.BuildPublishingScreen(app, pages, appState)
	publishSuccessScreen := pageviews.BuildPublishSuccessScreen(app, pages, appState)
	pages.AddPage("welcome", welcomeScreen, true, visibleScreen.welcomeVisible)
	pages.AddPage("oauth-waiting", oauthWaitingScreen, true, false)
	pages.AddPage("auth-success", authSuccessScreen, true, false)
	pages.AddPage("create-series", createSeriesScreen, true, false)
	pages.AddPage("select-series", selectSeriesScreen, true, visibleScreen.selectSeries)
	pages.AddPage("select-project", selectProjectScreen, true, false)
	pages.AddPage("search-project", searchProjectScreen, true, false)
	pages.AddPage("analyzing-project", analyzingProjectScreen, true, false)
	pages.AddPage("generating", generatingScreen, true, false)
	pages.AddPage("select-screenshots", selectScreenshotsScreen, true, false)
	pages.AddPage("publish-confirm", publishConfirmScreen, true, false)
	pages.AddPage("publishing", publishingScreen, true, false)
	pages.AddPage("publish-success", publishSuccessScreen, true, false)

	currentPage := ""
	pages.SetChangedFunc(func() {
		visiblePages := pages.GetPageNames(true)
		if len(visiblePages) == 0 || visiblePages[0] == currentPage {
			return
		}

		currentPage = visiblePages[0]
		switch currentPage {
		case "select-series":
			pageviews.SetSelectSeries(pages, appState)
		case "analyzing-project":
			pageviews.SetAnalyzingProject(app, appState)
		case "generating":
			pageviews.SetGenerating(app, env, appState)
		case "select-screenshots":
			pageviews.SetSelectScreenshots(appState)
		case "publish-confirm":
			pageviews.SetPublishConfirm(appState)
		case "publishing":
			pageviews.SetPublishing(app, pages, appState)
		case "publish-success":
			pageviews.SetPublishSuccess(appState)
		}
	})

	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape:
			if currentPage == "publishing" || currentPage == "publish-confirm" || currentPage == "select-screenshots" {
				return event
			}
			app.Stop()
			return nil
		case tcell.KeyCtrlC:
			app.Stop()
			return nil
		}

		return event
	})

	pageviews.SetSelectSeries(pages, appState)

	return app.SetRoot(pages, true).SetFocus(pages).Run()
}
