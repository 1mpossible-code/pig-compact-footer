package compactfooter

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/MichaelKinsy/PiG/extensions/sdk/tui"
)

func TestFooter(t *testing.T) {
	var branch []map[string]any
	err := json.Unmarshal([]byte(`[
		{"type":"message","message":{"role":"assistant","usage":{"input":105300,"output":37000,"cost":{"total":1.09}}}},
		{"type":"message","message":{"role":"user"}}
	]`), &branch)
	if err != nil {
		t.Fatal(err)
	}
	pct := 20.0
	f := footer{model: "openai-codex/gpt-6.2-sol", cwd: "personal/DAO", usage: &sdk.ContextUsage{Percent: &pct}, totals: sumUsage(branch)}
	wide := f.render(120, sdk.UITheme{}, 37*time.Minute+41*time.Second, "feat/campus-day-planner", nil)[0]
	for _, segment := range []string{"openai-codex/gpt-6.2-sol", "105.3k/37.0k", "$1.09", "20%", "personal/DAO", "feat/campus-day-planner"} {
		if !strings.Contains(wide, segment) {
			t.Errorf("missing %q in %q", segment, wide)
		}
	}
	if narrow := f.render(18, sdk.UITheme{}, 0, "分支", nil)[0]; tui.VisibleWidth(narrow) > 18 {
		t.Errorf("footer exceeds pane width: %q", narrow)
	}
}
