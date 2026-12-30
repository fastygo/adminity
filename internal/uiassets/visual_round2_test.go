package uiassets

import (
	"strings"
	"testing"
)

func TestSecondVisualAcceptanceCSS(t *testing.T) {
	css := read(t, "web", "src", "styles", "app.css")
	want := []string{
		"height: 32px; min-height: 32px; line-height: 24px;",
		".notif-button { position: relative; }",
		"position: absolute; top: 0; right: 0; width: max-content; min-width: 16px; max-width: 100%;",
		".chart-legend .swatch { display: inline-block; width: 16px; height: 8px;",
		"position: absolute; top: 4px; left: 4px; width: 16px; height: 16px;",
		":root[data-density=\"compact\"] button[role=\"switch\"]::after { top: 4px; left: 4px; width: 8px; height: 8px; }",
		":root[data-density=\"compact\"] .empty .icon-svg { width: 16px; height: 16px; }",
		":root[data-density=\"compact\"] .nav .icon-svg,",
		":root[data-density=\"compact\"] input[type=\"date\"],",
		":root[data-density=\"compact\"] input[type=\"datetime-local\"],",
	}
	for _, w := range want {
		if !strings.Contains(css, w) {
			t.Errorf("app.css is missing %q", w)
		}
	}
}
