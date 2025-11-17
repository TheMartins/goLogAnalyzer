package parser

import (
	"bufio"
	"os"
	"strings"
	"time"

	"github.com/username/gologanalyzer/internal/model"
)

// ParseFile reads a simple log file where each line is:
// RFC3339TIMESTAMP LEVEL MESSAGE
// Example:
// 2025-10-28T15:04:05Z INFO service started
func ParseFile(path string) ([]model.LogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	s := bufio.NewScanner(f)
	out := make([]model.LogEntry, 0)
	for s.Scan() {
		line := s.Text()
		parts := strings.SplitN(line, " ", 3)
		if len(parts) < 3 {
			continue
		}
		t, err := time.Parse(time.RFC3339, parts[0])
		if err != nil {
			// skip unparsable timestamps
			continue
		}
		out = append(out, model.LogEntry{Timestamp: t, Level: parts[1], Message: parts[2]})
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
