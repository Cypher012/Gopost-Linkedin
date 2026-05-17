package pages

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var authSuccessSummary *tview.TextView

func BuildAuthSuccessScreen(router *tview.Pages) tview.Primitive {
	connectionSummary := buildAuthSuccessSummary()
	action := buildAuthSuccessAction()
	layout := centeredPage(buildAuthSuccessCard(connectionSummary, action))

	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEnter {
			router.SwitchToPage("create-series")
		}
		return event
	})

	return layout
}

func buildAuthSuccessSummary() *tview.TextView {
	connectionSummary := tview.NewTextView().
		SetText(` ✓ LinkedIn connected

  Loading account details...

  You're ready to turn your latest code change into a polished post.
`).
		SetTextAlign(tview.AlignLeft).
		SetTextColor(bodyColor)
	connectionSummary.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" ready to publish ").
		SetTitleColor(mutedColor).
		SetTitleAlign(tview.AlignLeft).
		SetBorderPadding(1, 1, 2, 2)
	authSuccessSummary = connectionSummary

	return connectionSummary
}

func buildAuthSuccessAction() *tview.TextView {
	return tview.NewTextView().
		SetText("Press Enter to create your first draft  •  Press Esc to quit").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func buildAuthSuccessCard(connectionSummary, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(HeaderContainer("connected"), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(connectionSummary, 10, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(action, 1, 0, false)
}
