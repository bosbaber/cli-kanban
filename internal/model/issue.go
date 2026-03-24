package model

import "time"

// Valid states for an issue.
var ValidStates = []string{"backlog", "todo", "inprogress", "done"}

// Valid priorities for an issue.
var ValidPriorities = []string{"low", "medium", "high", "critical"}

// Issue represents a kanban issue.
type Issue struct {
	ID           int64     `json:"id"`
	Reference    string    `json:"reference"`
	Summary      string    `json:"summary"`
	Description  string    `json:"description,omitempty"`
	Priority     string    `json:"priority"`
	State        string    `json:"state"`
	DueDate      string    `json:"due_date,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	LastModified time.Time `json:"last_modified"`
}

// IsValidState checks if a state string is valid.
func IsValidState(s string) bool {
	for _, v := range ValidStates {
		if v == s {
			return true
		}
	}
	return false
}

// IsValidPriority checks if a priority string is valid.
func IsValidPriority(p string) bool {
	for _, v := range ValidPriorities {
		if v == p {
			return true
		}
	}
	return false
}
