package analyzer

import "github.com/username/gologanalyzer/internal/model"

// CountByLevel returns a map from log level to number of entries.
func CountByLevel(entries []model.LogEntry) map[string]int {
	m := make(map[string]int)
	for _, e := range entries {
		m[e.Level]++
	}
	return m
}
