package analyzer

import (
	"testing"
	"time"

	"github.com/username/gologanalyzer/internal/model"
)

func TestCountByLevel(t *testing.T) {
	entries := []model.LogEntry{
		{Timestamp: time.Now(), Level: "INFO", Message: "a"},
		{Timestamp: time.Now(), Level: "ERROR", Message: "b"},
		{Timestamp: time.Now(), Level: "INFO", Message: "c"},
	}
	counts := CountByLevel(entries)
	if counts["INFO"] != 2 || counts["ERROR"] != 1 {
		t.Fatalf("unexpected counts: %v", counts)
	}
}
