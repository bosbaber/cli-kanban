package model

import "testing"

func TestIsValidState(t *testing.T) {
	valid := []string{"backlog", "todo", "inprogress", "done"}
	for _, s := range valid {
		if !IsValidState(s) {
			t.Errorf("IsValidState(%q) = false, want true", s)
		}
	}

	invalid := []string{"review", "BACKLOG", "Todo", "in-progress", "", "unknown"}
	for _, s := range invalid {
		if IsValidState(s) {
			t.Errorf("IsValidState(%q) = true, want false", s)
		}
	}
}

func TestIsValidPriority(t *testing.T) {
	valid := []string{"low", "medium", "high", "critical"}
	for _, p := range valid {
		if !IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = false, want true", p)
		}
	}

	invalid := []string{"urgent", "LOW", "Medium", "", "unknown"}
	for _, p := range invalid {
		if IsValidPriority(p) {
			t.Errorf("IsValidPriority(%q) = true, want false", p)
		}
	}
}
