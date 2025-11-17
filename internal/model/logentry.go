package model

import "time"

// LogEntry is a simple representation of a single log line.
type LogEntry struct {
	Timestamp time.Time
	Level     string
	Message   string
}
