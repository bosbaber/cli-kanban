package store

import (
	"strings"
	"testing"

	"github.com/bosbaber/cli-kanban/internal/db"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	database, err := db.OpenInMemory()
	if err != nil {
		t.Fatalf("OpenInMemory: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return New(database)
}

func TestCreateIssue_Basic(t *testing.T) {
	s := newTestStore(t)

	ref, err := s.CreateIssue("Fix the login bug", "Users cannot log in", "medium", "backlog", "")
	if err != nil {
		t.Fatalf("CreateIssue: %v", err)
	}

	if !strings.Contains(ref, "fix-the-login-bug") {
		t.Errorf("reference %q doesn't contain slug", ref)
	}
}

func TestCreateIssue_InvalidState(t *testing.T) {
	s := newTestStore(t)

	_, err := s.CreateIssue("Test", "", "medium", "review", "")
	if err == nil {
		t.Fatal("expected error for invalid state")
	}
	if !strings.Contains(err.Error(), "invalid state") {
		t.Errorf("error %q doesn't mention 'invalid state'", err.Error())
	}
}

func TestCreateIssue_InvalidPriority(t *testing.T) {
	s := newTestStore(t)

	_, err := s.CreateIssue("Test", "", "urgent", "backlog", "")
	if err == nil {
		t.Fatal("expected error for invalid priority")
	}
	if !strings.Contains(err.Error(), "invalid priority") {
		t.Errorf("error %q doesn't mention 'invalid priority'", err.Error())
	}
}

func TestCreateIssue_CollisionSuffix(t *testing.T) {
	s := newTestStore(t)

	ref1, err := s.CreateIssue("Do the thing", "", "medium", "backlog", "")
	if err != nil {
		t.Fatalf("CreateIssue 1: %v", err)
	}
	ref2, err := s.CreateIssue("Do the thing", "", "medium", "backlog", "")
	if err != nil {
		t.Fatalf("CreateIssue 2: %v", err)
	}

	if ref1 == ref2 {
		t.Errorf("duplicate references: %q == %q", ref1, ref2)
	}
	if !strings.HasSuffix(ref2, "-2") {
		t.Errorf("second reference %q should end with -2", ref2)
	}
}

func TestGetIssue_Exact(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Find me", "", "high", "todo", "")

	issue, err := s.GetIssue(ref)
	if err != nil {
		t.Fatalf("GetIssue: %v", err)
	}
	if issue.Summary != "Find me" {
		t.Errorf("summary = %q, want 'Find me'", issue.Summary)
	}
}

func TestGetIssue_Partial(t *testing.T) {
	s := newTestStore(t)

	_, _ = s.CreateIssue("Find me partial", "", "high", "todo", "")

	issue, err := s.GetIssue("find-me-partial")
	if err != nil {
		t.Fatalf("GetIssue partial: %v", err)
	}
	if issue.Summary != "Find me partial" {
		t.Errorf("summary = %q, want 'Find me partial'", issue.Summary)
	}
}

func TestGetIssue_NotFound(t *testing.T) {
	s := newTestStore(t)

	_, err := s.GetIssue("nonexistent-issue")
	if err == nil {
		t.Fatal("expected error for nonexistent issue")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error %q doesn't mention 'not found'", err.Error())
	}
}

func TestListIssues_All(t *testing.T) {
	s := newTestStore(t)

	_, _ = s.CreateIssue("Issue one", "", "low", "backlog", "")
	_, _ = s.CreateIssue("Issue two", "", "high", "todo", "")

	issues, err := s.ListIssues("", "")
	if err != nil {
		t.Fatalf("ListIssues: %v", err)
	}
	if len(issues) != 2 {
		t.Errorf("got %d issues, want 2", len(issues))
	}
}

func TestListIssues_FilterByState(t *testing.T) {
	s := newTestStore(t)

	_, _ = s.CreateIssue("Issue one", "", "low", "backlog", "")
	_, _ = s.CreateIssue("Issue two", "", "high", "todo", "")

	issues, err := s.ListIssues("todo", "")
	if err != nil {
		t.Fatalf("ListIssues: %v", err)
	}
	if len(issues) != 1 {
		t.Errorf("got %d issues, want 1", len(issues))
	}
	if issues[0].Summary != "Issue two" {
		t.Errorf("summary = %q, want 'Issue two'", issues[0].Summary)
	}
}

func TestListIssues_FilterByPriority(t *testing.T) {
	s := newTestStore(t)

	_, _ = s.CreateIssue("Low pri", "", "low", "backlog", "")
	_, _ = s.CreateIssue("High pri", "", "high", "backlog", "")

	issues, err := s.ListIssues("", "high")
	if err != nil {
		t.Fatalf("ListIssues: %v", err)
	}
	if len(issues) != 1 {
		t.Errorf("got %d issues, want 1", len(issues))
	}
}

func TestListIssues_Empty(t *testing.T) {
	s := newTestStore(t)

	issues, err := s.ListIssues("", "")
	if err != nil {
		t.Fatalf("ListIssues: %v", err)
	}
	if len(issues) != 0 {
		t.Errorf("got %d issues, want 0", len(issues))
	}
}

func TestMoveIssue(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Move me", "", "medium", "backlog", "")

	if err := s.MoveIssue(ref, "todo"); err != nil {
		t.Fatalf("MoveIssue: %v", err)
	}

	issue, _ := s.GetIssue(ref)
	if issue.State != "todo" {
		t.Errorf("state = %q, want 'todo'", issue.State)
	}
}

func TestMoveIssue_InvalidState(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Move me", "", "medium", "backlog", "")

	err := s.MoveIssue(ref, "review")
	if err == nil {
		t.Fatal("expected error for invalid state")
	}
	if !strings.Contains(err.Error(), "invalid state") {
		t.Errorf("error %q doesn't mention 'invalid state'", err.Error())
	}
}

func TestMoveIssue_NotFound(t *testing.T) {
	s := newTestStore(t)

	err := s.MoveIssue("nonexistent", "todo")
	if err == nil {
		t.Fatal("expected error for nonexistent issue")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error %q doesn't mention 'not found'", err.Error())
	}
}

func TestAddComment(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Comment me", "", "medium", "backlog", "")

	if err := s.AddComment(ref, "First comment"); err != nil {
		t.Fatalf("AddComment: %v", err)
	}

	events, _ := s.GetHistory(ref)
	found := false
	for _, e := range events {
		if e.EventType == "comment" && e.Detail == "First comment" {
			found = true
		}
	}
	if !found {
		t.Error("comment event not found in history")
	}
}

func TestAddComment_NotFound(t *testing.T) {
	s := newTestStore(t)

	err := s.AddComment("nonexistent", "nope")
	if err == nil {
		t.Fatal("expected error for nonexistent issue")
	}
}

func TestEditIssue_Priority(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Edit me", "", "low", "backlog", "")

	high := "high"
	if err := s.EditIssue(ref, nil, nil, &high, nil); err != nil {
		t.Fatalf("EditIssue: %v", err)
	}

	issue, _ := s.GetIssue(ref)
	if issue.Priority != "high" {
		t.Errorf("priority = %q, want 'high'", issue.Priority)
	}
}

func TestEditIssue_Description(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Edit desc", "Old desc", "medium", "backlog", "")

	newDesc := "New desc"
	if err := s.EditIssue(ref, nil, &newDesc, nil, nil); err != nil {
		t.Fatalf("EditIssue: %v", err)
	}

	issue, _ := s.GetIssue(ref)
	if issue.Description != "New desc" {
		t.Errorf("description = %q, want 'New desc'", issue.Description)
	}
}

func TestEditIssue_InvalidPriority(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Edit bad", "", "medium", "backlog", "")

	urgent := "urgent"
	err := s.EditIssue(ref, nil, nil, &urgent, nil)
	if err == nil {
		t.Fatal("expected error for invalid priority")
	}
}

func TestEditIssue_NotFound(t *testing.T) {
	s := newTestStore(t)

	high := "high"
	err := s.EditIssue("nonexistent", nil, nil, &high, nil)
	if err == nil {
		t.Fatal("expected error for nonexistent issue")
	}
}

func TestEditIssue_LogsModifiedEvent(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Edit events", "", "low", "backlog", "")

	high := "high"
	_ = s.EditIssue(ref, nil, nil, &high, nil)

	events, _ := s.GetHistory(ref)
	found := false
	for _, e := range events {
		if e.EventType == "modified" && e.FieldName == "priority" {
			found = true
		}
	}
	if !found {
		t.Error("modified event not found in history")
	}
}

func TestDeleteIssue(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Delete me", "", "medium", "backlog", "")

	if err := s.DeleteIssue(ref); err != nil {
		t.Fatalf("DeleteIssue: %v", err)
	}

	_, err := s.GetIssue(ref)
	if err == nil {
		t.Error("expected issue to be gone after delete")
	}
}

func TestDeleteIssue_NotFound(t *testing.T) {
	s := newTestStore(t)

	err := s.DeleteIssue("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent issue")
	}
}

func TestGetHistory_CreatedEvent(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("History test", "", "medium", "backlog", "")

	events, err := s.GetHistory(ref)
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	if len(events) < 1 {
		t.Fatal("expected at least one event")
	}
	if events[0].EventType != "created" {
		t.Errorf("first event type = %q, want 'created'", events[0].EventType)
	}
}

func TestGetHistory_TransitionEvent(t *testing.T) {
	s := newTestStore(t)

	ref, _ := s.CreateIssue("Transition test", "", "medium", "backlog", "")
	_ = s.MoveIssue(ref, "todo")

	events, _ := s.GetHistory(ref)
	found := false
	for _, e := range events {
		if e.EventType == "transition" && e.OldValue == "backlog" && e.NewValue == "todo" {
			found = true
		}
	}
	if !found {
		t.Error("transition event not found")
	}
}

func TestGetHistory_NotFound(t *testing.T) {
	s := newTestStore(t)

	_, err := s.GetHistory("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent issue")
	}
}
