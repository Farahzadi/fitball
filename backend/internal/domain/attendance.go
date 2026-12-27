package domain

import "time"

// AttendanceEntry represents one player marked as present for this week's game.
type AttendanceEntry struct {
	PlayerID string    `json:"playerId"`
	MarkedAt time.Time `json:"markedAt"`
}

// AttendanceState holds the ordered list of players marked as present.
type AttendanceState struct {
	PresentPlayerIDs []string          `json:"presentPlayerIds"`
	Entries          []AttendanceEntry `json:"entries"`
}
