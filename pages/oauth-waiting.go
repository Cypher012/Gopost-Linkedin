package pages

import (
	"github.com/rivo/tview"
)

var oauthManualLink *tview.TextView

func BuildOAuthWaitingScreen(router *tview.Pages) tview.Primitive {
	card := buildOAuthWaitingCard(
		buildOAuthStatus(),
		buildOAuthInstructions(),
		buildOAuthManualLink(),
		buildOAuthFooter(),
	)

	return centeredPage(card)
}

func buildOAuthStatus() *tview.TextView {
	return tview.NewTextView().
		SetText("⠸  waiting for LinkedIn authorization...").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func buildOAuthInstructions() *tview.TextView {
	instructions := tview.NewTextView().
		SetText(`Complete the login in your browser, then return here.

Gopost is listening for the authorization callback. Once LinkedIn approves the
connection, this screen will continue automatically.`).
		SetTextAlign(tview.AlignLeft).
		SetTextColor(bodyColor)
	instructions.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" what to do ").
		SetTitleColor(mutedColor).
		SetTitleAlign(tview.AlignLeft).
		SetBorderPadding(1, 1, 2, 2)

	return instructions
}

func buildOAuthManualLink() *tview.TextView {
	link := tview.NewTextView().
		SetText("Browser did not open?\n\nPreparing login link...").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(linkColor)
	link.SetBorder(true).
		SetBorderColor(panelColor).
		SetTitle(" manual link ").
		SetTitleColor(mutedColor).
		SetTitleAlign(tview.AlignLeft).
		SetBorderPadding(1, 1, 2, 2)
	oauthManualLink = link

	return link
}

func buildOAuthFooter() *tview.TextView {
	return tview.NewTextView().
		SetText("Press Esc to cancel").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(mutedColor)
}

func buildOAuthWaitingCard(status, instructions, link, footer tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(HeaderContainer("connecting"), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(status, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(instructions, 9, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(link, 12, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(footer, 1, 0, false)
}
