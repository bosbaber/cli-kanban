package model

import "time"

// Event types.
const (
	EventCreated    = "created"
	EventTransition = "transition"
	EventModified   = "modified"
	EventComment    = "comment"
	EventDeleted    = "deleted"
)

// Event represents a history event for an issue.
type Event struct {
	ID        int64     `json:"id"`
	IssueID   int64     `json:"issue_id"`
	EventType string    `json:"event_type"`
	OldValue  string    `json:"old_value,omitempty"`
	NewValue  string    `json:"new_value,omitempty"`
	FieldName string    `json:"field_name,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
