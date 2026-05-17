package pages

import (
	"fmt"
	"linkedin-bot/state"
	"sort"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

var selectSeriesList *tview.List
var randomSeries = &state.Series{
	ID:   "random",
	Name: "Random post",
	Type: state.SeriesRandom,
}

func SetSelectSeries(pages *tview.Pages, appState *state.AppState) {
	if selectSeriesList == nil {
		return
	}

	series, err := loadSeries()
	if err != nil {
		return
	}

	updateSeriesList(selectSeriesList, series, appState)
}

func BuildSelectSeriesScreen(app *tview.Application, pages *tview.Pages, appState *state.AppState) tview.Primitive {
	series, err := loadSeries()
	if err != nil {
		return nil
	}

	appState.SelectedSeries = randomSeries

	seriesTypeRow := buildSelectSeriesRow(series, appState)
	action := buildSelectSeriesAction()
	layout := centeredPage(buildSelectSeriesCard(seriesTypeRow, action))

	layout.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'n' {
			pages.SwitchToPage("create-series")
		}
		if event.Key() == tcell.KeyEnter {
			if appState.SelectedSeries == nil {
				pages.SwitchToPage("create-series")
				return nil
			}
			pages.SwitchToPage("select-project")
		}
		return event
	})

	return layout
}

func loadSeries() ([]*state.Series, error) {
	series, err := state.LoadAllSeries()
	if err != nil {
		return nil, err
	}

	sort.Slice(series, func(i, j int) bool {
		return series[i].CreatedAt.After(series[j].CreatedAt)
	})

	return series, nil
}

func buildSelectSeriesRow(series []*state.Series, appState *state.AppState) tview.Primitive {
	seriesTypeParagraph := tview.NewTextView().
		SetText("which series?").
		SetTextColor(brandColor)

	seriesTypeContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(seriesTypeParagraph, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(buildSeriesList(series, appState), 10, 0, true)

	return tview.NewFlex().
		AddItem(seriesTypeContainer, 60, 0, true).
		AddItem(nil, 0, 1, false).
		AddItem(nil, 0, 1, false)
}

func buildSeriesList(series []*state.Series, appState *state.AppState) *tview.List {
	selectSeriesList = tview.NewList()
	selectSeriesList.SetHighlightFullLine(true).
		SetSelectedTextColor(brandColor).
		SetSelectedBackgroundColor(tcell.ColorDefault)

	updateSeriesList(selectSeriesList, series, appState)

	return selectSeriesList
}

func updateSeriesList(list *tview.List, series []*state.Series, appState *state.AppState) {
	series = withRandomSeries(series)

	seriesTextList := []string{}
	for _, seriesItem := range series {
		text := fmt.Sprintf(`%s - (%s)`, seriesItem.Name, seriesItem.Type)
		seriesTextList = append(seriesTextList, text)
	}

	updateCheckboxList(list, seriesTextList, 0, func(index int) {
		if index >= 0 && index < len(series) {
			appState.SelectedSeries = series[index]
		}
	})

	appState.SelectedSeries = series[0]
}

func withRandomSeries(series []*state.Series) []*state.Series {
	result := make([]*state.Series, 0, len(series)+1)
	result = append(result, randomSeries)
	result = append(result, series...)
	return result
}

func buildSelectSeriesAction() *tview.TextView {
	return tview.NewTextView().
		SetText(" ↑↓ navigate   enter select   n new tracked series ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func buildSelectSeriesCard(seriesTypeRow, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(HeaderContainer("select series"), 5, 0, false).
		AddItem(nil, 2, 0, false).
		AddItem(seriesTypeRow, 12, 0, true).
		AddItem(nil, 1, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 5, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(nil, 1, 0, false)
}
