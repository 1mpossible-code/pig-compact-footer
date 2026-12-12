package compactfooter

import (
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/MichaelKinsy/PiG/extensions/sdk/tui"
)

func Extension() *sdk.Extension {
	ext := sdk.New("compact-footer")
	started := time.Now()
	refresh := func(ctx sdk.Context, _ map[string]any) (any, error) {
		if !ctx.HasUI() || ctx.Mode() == "rpc" {
			return nil, nil
		}
		branch, err := ctx.SessionManager().GetBranch(nil)
		if err != nil {
			return nil, err
		}
		usage, err := ctx.GetContextUsage()
		if err != nil {
			return nil, err
		}
		thinking, err := ctx.GetThinkingLevel()
		if err != nil {
			return nil, err
		}
		data := footer{model: ctx.ModelQualified(), thinking: thinking, cwd: shortPath(ctx.Cwd()), usage: usage, totals: sumUsage(branch)}
		// Render from a snapshot; only branch, theme, and statuses are live SDK caches.
		return nil, ctx.SetFooterRenderer(func(width int) []string {
			git, _ := ctx.FooterData().GitBranch()
			status := ctx.FooterData().ExtensionStatuses()
			return data.render(width, ctx.UITheme(), time.Since(started), git, status)
		})
	}
	for _, event := range []string{sdk.EventSessionStart, sdk.EventAgentStart, sdk.EventTurnEnd, sdk.EventAgentSettled,
		sdk.EventSessionTree, sdk.EventSessionCompact, sdk.EventModelSelect, sdk.EventThinkingLevelSelect} {
		ext.OnEvent(event, refresh)
	}
	return ext
}

type totals struct {
	input, output int
	cost          float64
}

func sumUsage(branch []map[string]any) totals {
	var total totals
	for _, entry := range branch {
		message, _ := entry["message"].(map[string]any)
		if entry["type"] != "message" || message["role"] != "assistant" {
			continue
		}
		usage, _ := message["usage"].(map[string]any)
		input, _ := usage["input"].(float64)
		output, _ := usage["output"].(float64)
		cost, _ := usage["cost"].(map[string]any)
		dollars, _ := cost["total"].(float64)
		total.input += int(input)
		total.output += int(output)
		total.cost += dollars
	}
	return total
}

type footer struct {
	model, thinking, cwd string
	usage                *sdk.ContextUsage
	totals               totals
}

func (f footer) render(width int, theme sdk.UITheme, elapsed time.Duration, git string, statuses map[string]string) []string {
	if width < 1 {
		return nil
	}
	tone := "muted"
	switch f.thinking {
	case "high", "xhigh":
		tone = "warning"
	case "medium":
		tone = "accent"
	case "low":
		tone = "dim"
	}
	pct, pctTone := "—", "muted"
	if f.usage != nil && f.usage.Percent != nil {
		value := *f.usage.Percent
		pct, pctTone = fmt.Sprintf("%.0f%%", value), "success"
		if value > 75 {
			pctTone = "error"
		} else if value > 50 {
			pctTone = "warning"
		}
	}
	model := f.model
	if model == "" {
		model = "no-model"
	}
	parts := []string{
		theme.Fg(tone, "◆") + " " + theme.Fg("accent", clean(model)),
		theme.Fg("accent", tokens(f.totals.input)+"/"+tokens(f.totals.output)) + " " +
			theme.Fg("warning", fmt.Sprintf("$%.2f", f.totals.cost)) + " " + theme.Fg(pctTone, pct),
		theme.Fg("dim", elapsed.Truncate(time.Second).String()),
		theme.Fg("muted", "⌂ "+clean(f.cwd)),
	}
	if git != "" {
		parts = append(parts, theme.Fg("accent", "⎇ "+clean(git)))
	}
	rows := []string{tui.TruncateToWidth(strings.Join(parts, theme.Fg("dim", " | ")), width, "…", false)}
	if len(statuses) > 0 {
		rows = append(rows, statusLine(statuses, width))
	}
	return rows
}

func statusLine(statuses map[string]string, width int) string {
	keys := make([]string, 0, len(statuses))
	for key := range statuses {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(statuses[key]))
	}
	return tui.TruncateToWidth(strings.Join(lines, " "), width, "…", false)
}

func tokens(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%.1fk", float64(n)/1000)
}

func clean(label string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, label)
}

func shortPath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		return path
	}
	return strings.Join(parts[len(parts)-2:], "/")
}
