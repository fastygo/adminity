package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/fastygo/core/panel"
)

// registerExtraLocales registers interface languages listed in ADMINITY_LOCALES, a JSON array of
// {"code", "label", "dir", "messages"} objects, through Panel.AddLocale. Core ships en and ru;
// the variable lets a deployment or an end-to-end test add languages such as the RTL test locale he.
func registerExtraLocales(p *panel.Panel) error {
	raw := strings.TrimSpace(os.Getenv("ADMINITY_LOCALES"))
	if raw == "" {
		return nil
	}
	var locales []panel.LocaleDef
	if err := json.Unmarshal([]byte(raw), &locales); err != nil {
		return fmt.Errorf("ADMINITY_LOCALES must be a JSON array of locales: %w", err)
	}
	for _, loc := range locales {
		if err := p.AddLocale(loc); err != nil {
			return fmt.Errorf("ADMINITY_LOCALES: %w", err)
		}
	}
	return nil
}
