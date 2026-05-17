package pages

import (
	"linkedin-bot/state"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type seriesResponse struct {
	DocumentText string
	SeriesType   state.SeriesType
	DaysText     string
}

type createSeriesForm struct {
	documentInput  *tview.Form
	documentField  *tview.InputField
	documentRow    tview.Primitive
	seriesTypeList *tview.List
	seriesTypeRow  tview.Primitive
	daysInput      *tview.Form
	daysField      *tview.InputField
	daysRow        tview.Primitive
}

var selectSeries = []state.SeriesType{
	state.SeriesStructured,
	state.SeriesOpenEnded,
}

func BuildCreateSeriesScreen(app *tview.Application, pages *tview.Pages) tview.Primitive {
	newSeries := seriesResponse{}
	form := buildCreateSeriesForm(&newSeries)
	action := buildCreateSeriesAction()
	card := buildCreateSeriesCard(form.documentRow, form.seriesTypeRow, form.daysRow, action)
	focusables := []tview.Primitive{form.documentInput, form.seriesTypeList, form.daysInput}
	focusIndex := 0

	card.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event = elementFocusTab(app, event, focusables, &focusIndex); event == nil {
			return nil
		}
		if event.Key() == tcell.KeyEnter {
			submitCreateSeries(pages, &newSeries, form)
			return nil
		}
		if event.Key() == tcell.KeyEsc {
			pages.SwitchToPage("select-series")
			return nil
		}
		return event
	})

	return centeredPage(card)
}

func buildCreateSeriesForm(newSeries *seriesResponse) createSeriesForm {
	documentInput, documentField, documentRow := buildDocumentTextField(newSeries)
	seriesTypeList, seriesTypeRow := buildSeriesTypeField(newSeries)
	daysInput, daysField, daysRow := buildDaysField(newSeries)

	return createSeriesForm{
		documentInput:  documentInput,
		documentField:  documentField,
		documentRow:    documentRow,
		seriesTypeList: seriesTypeList,
		seriesTypeRow:  seriesTypeRow,
		daysInput:      daysInput,
		daysField:      daysField,
		daysRow:        daysRow,
	}
}

func buildDocumentTextField(newSeries *seriesResponse) (*tview.Form, *tview.InputField, tview.Primitive) {
	documentTextParagraph := tview.NewTextView().
		SetText("what are you documenting?").
		SetTextColor(brandColor)

	documentTextInput := tview.NewForm().
		AddInputField("> ", "", 40, nil, nil).
		SetLabelColor(brandColor).
		SetFieldBackgroundColor(tcell.ColorDefault)

	documentTextInputfield := documentTextInput.GetFormItem(0).(*tview.InputField)
	documentTextInputfield.SetChangedFunc(func(text string) {
		newSeries.DocumentText = text
	})

	documentTextContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(documentTextParagraph, 1, 0, false).
		AddItem(documentTextInput, 3, 0, true)

	documentTextInputRow := tview.NewFlex().
		AddItem(documentTextContainer, 60, 0, true).
		AddItem(nil, 0, 1, false).
		AddItem(nil, 0, 1, false)

	return documentTextInput, documentTextInputfield, documentTextInputRow
}

func buildSeriesTypeField(newSeries *seriesResponse) (*tview.List, tview.Primitive) {
	seriesTypeParagraph := tview.NewTextView().
		SetText("series type").
		SetTextColor(brandColor)

	seriesItems := []string{
		`Structured  -  has a defined total  (Day 4/100)`,
		`Open-ended  -  no total, just count up  (Post 12)`,
	}

	newSeries.SeriesType = selectSeries[0]
	seriesTypeList := checkboxList(seriesItems, 0, func(index int) {
		if index >= 0 && index < len(selectSeries) {
			newSeries.SeriesType = selectSeries[index]
		}
	})

	seriesTypeContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(seriesTypeParagraph, 1, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(seriesTypeList, 6, 0, true)

	seriesTypeRow := tview.NewFlex().
		AddItem(seriesTypeContainer, 60, 0, true).
		AddItem(nil, 0, 1, false).
		AddItem(nil, 0, 1, false)

	return seriesTypeList, seriesTypeRow
}

func buildDaysField(newSeries *seriesResponse) (*tview.Form, *tview.InputField, tview.Primitive) {
	daysParagraph := tview.NewTextView().
		SetText(`How many days? (structured only)`).
		SetTextColor(brandColor)

	daysInput := tview.NewForm().
		AddInputField("> ", "", 40, nil, nil).
		SetLabelColor(brandColor).
		SetFieldBackgroundColor(tcell.ColorDefault)

	daysInputfield := daysInput.GetFormItem(0).(*tview.InputField)
	daysInputfield.SetChangedFunc(func(text string) {
		newSeries.DaysText = text
	})

	daysContainer := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(daysParagraph, 1, 0, false).
		AddItem(daysInput, 3, 0, true)

	return daysInput, daysInputfield, daysContainer
}

func buildCreateSeriesAction() *tview.TextView {
	return tview.NewTextView().
		SetText(" tab next field   ↑↓ choose type   enter create series   esc back ").
		SetTextAlign(tview.AlignCenter).
		SetTextColor(accentColor)
}

func buildCreateSeriesCard(documentRow, seriesTypeRow, daysRow, action tview.Primitive) *tview.Flex {
	return tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(nil, 4, 0, false).
		AddItem(HeaderContainer("new series"), 5, 0, false).
		AddItem(nil, 1, 0, false).
		AddItem(documentRow, 5, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(seriesTypeRow, 8, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(daysRow, 5, 0, true).
		AddItem(nil, 1, 0, false).
		AddItem(action, 1, 0, false).
		AddItem(nil, 1, 0, false)
}

func submitCreateSeries(pages *tview.Pages, newSeries *seriesResponse, form createSeriesForm) {
	documentText := strings.TrimSpace(form.documentField.GetText())
	selectSeriesText := selectSeries[form.seriesTypeList.GetCurrentItem()]
	daysText := strings.TrimSpace(form.daysField.GetText())

	if documentText == "" || (selectSeriesText == state.SeriesStructured && daysText == "") {
		return
	}

	days, ok := parseSeriesDays(pages, selectSeriesText, daysText)
	if !ok {
		return
	}

	newSeries.DocumentText = documentText
	newSeries.SeriesType = selectSeriesText
	newSeries.DaysText = daysText

	if err := saveNewSeries(newSeries, days); err != nil {
		return
	}

	pages.SwitchToPage("select-series")
}

func parseSeriesDays(pages *tview.Pages, seriesType state.SeriesType, daysText string) (int, bool) {
	if seriesType != state.SeriesStructured {
		return 0, true
	}

	parsedDays, err := strconv.Atoi(daysText)
	if err != nil || parsedDays < 1 {
		showModal(pages, "invalid day, please enter a positive integer number", func() {
			pages.SwitchToPage("create-series")
		})
		return 0, false
	}

	return parsedDays, true
}

func saveNewSeries(newSeries *seriesResponse, days int) error {
	if newSeries.SeriesType == state.SeriesRandom {
		return nil
	}

	s := &state.Series{
		ID:          slugify(newSeries.DocumentText),
		Name:        newSeries.DocumentText,
		Type:        newSeries.SeriesType,
		Total:       days,
		CurrentPost: 0,
		CreatedAt:   time.Now(),
	}

	return state.SaveSeries(s)
}
