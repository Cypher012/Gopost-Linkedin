package prompt

import (
	"fmt"
	"linkedin-bot/projectanalysis"
	"linkedin-bot/state"
	"strings"
)

func BuildPrompt(dir string, selectedSeries ...*state.Series) (ctxString, promptText string) {
	var series *state.Series
	if len(selectedSeries) > 0 {
		series = selectedSeries[0]
	}
	seriesPrompt := BuildSeriesPrompt(series)

	if projectanalysis.HasProjectChanges(dir) {
		return projectanalysis.GetChangedProjectContext(dir), joinPrompt(seriesPrompt, DiffPostPrompt)
	}

	ctx, _ := projectanalysis.GetProjectContext(dir)
	return ctx, joinPrompt(seriesPrompt, FirstPostPrompt)
}

func BuildSeriesPrompt(series *state.Series) string {
	if series == nil {
		return ""
	}

	nextPost := series.CurrentPost + 1
	var b strings.Builder

	fmt.Fprintf(&b, "# Series Context\n")
	fmt.Fprintf(&b, "This post belongs to the selected content series.\n\n")
	fmt.Fprintf(&b, "Series ID: %s\n", series.ID)
	fmt.Fprintf(&b, "Series name: %s\n", series.Name)
	fmt.Fprintf(&b, "Series type: %s\n", series.Type)
	fmt.Fprintf(&b, "Current post before generation: %d\n", series.CurrentPost)
	fmt.Fprintf(&b, "This generated post number: %d\n", nextPost)
	if series.Total > 0 {
		fmt.Fprintf(&b, "Series total: %d\n", series.Total)
	}
	if !series.CreatedAt.IsZero() {
		fmt.Fprintf(&b, "Created at: %s\n", series.CreatedAt.Format("2006-01-02T15:04:05Z07:00"))
	}
	if !series.LastPostedAt.IsZero() {
		fmt.Fprintf(&b, "Last posted at: %s\n", series.LastPostedAt.Format("2006-01-02T15:04:05Z07:00"))
	}

	b.WriteString("\n# Series Rules\n")
	switch series.Type {
	case state.SeriesStructured:
		if series.Total > 0 {
			fmt.Fprintf(&b, "- This is a structured series. If it feels natural, frame the post as installment %d of %d.\n", nextPost, series.Total)
		} else {
			fmt.Fprintf(&b, "- This is a structured series. If it feels natural, frame the post as installment %d.\n", nextPost)
		}
		b.WriteString("- Keep the post connected to the series theme, but do not force the series name into every paragraph.\n")
		b.WriteString("- Do not claim the whole series is complete unless the series data proves it.\n")
	case state.SeriesOpenEnded:
		fmt.Fprintf(&b, "- This is an open-ended series. If it feels natural, frame the post as post %d in the ongoing series.\n", nextPost)
		b.WriteString("- Do not mention a total number of posts or a final endpoint.\n")
		b.WriteString("- Keep the post useful as a standalone update even if the reader has not seen earlier posts.\n")
	case state.SeriesRandom:
		b.WriteString("- This is a random standalone post. Do not mention a day number, post number, installment, or series count.\n")
		b.WriteString("- Use the series name only as broad topic context, not as a visible label unless it genuinely improves the post.\n")
	default:
		b.WriteString("- Use the series as light topic context. Do not invent a schedule, count, or total.\n")
	}

	return b.String()
}

func joinPrompt(prefix, prompt string) string {
	if strings.TrimSpace(prefix) == "" {
		return prompt
	}

	return strings.TrimSpace(prefix) + "\n\n" + prompt
}
