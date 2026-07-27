package i18n

import (
	"regexp"
	"testing"
)

var idRe = regexp.MustCompile(`(?m)^\["?([a-zA-Z0-9._-]+)"?\]|^"([a-zA-Z0-9._-]+)"\s*=`)

// collectIDs reads the English catalog and returns every message id declared.
func collectIDs(t *testing.T) []string {
	t.Helper()
	data, err := localesFS.ReadFile("locales/en.toml")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range idRe.FindAllStringSubmatch(string(data), -1) {
		id := m[1]
		if id == "" {
			id = m[2]
		}
		if id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}
