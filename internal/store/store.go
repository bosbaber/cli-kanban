package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/bosbaber/cli-kanban/internal/model"
	"github.com/bosbaber/cli-kanban/internal/ref"
)

// Store provides CRUD operations for issues and events.
type Store struct {
	db *sql.DB
}

// New creates a new Store wrapping the given database connection.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// CreateIssue creates a new issue and returns its reference.
func (s *Store) CreateIssue(summary, description, priority, state, dueDate string) (string, error) {
	if !model.IsValidState(state) {
		return "", fmt.Errorf("invalid state: %q", state)
	}
	if !model.IsValidPriority(priority) {
		return "", fmt.Errorf("invalid priority: %q", priority)
	}

	now := time.Now()
	base := ref.Generate(summary, now)

	// Handle collision: try base, then base-2, base-3, ...
	reference := base
	for i := 1; ; i++ {
		if i > 1 {
			reference = ref.WithSuffix(base, i)
		}
		var exists int
		err := s.db.QueryRow("SELECT COUNT(*) FROM issues WHERE reference = ?", reference).Scan(&exists)
		if err != nil {
			return "", fmt.Errorf("checking reference collision: %w", err)
		}
		if exists == 0 {
			break
		}
	}

	result, err := s.db.Exec(
		`INSERT INTO issues (reference, summary, description, priority, state, due_date, created_at, last_modified)
		 VALUES (?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		reference, summary, description, priority, state, dueDate,
	)
	if err != nil {
		return "", fmt.Errorf("inserting issue: %w", err)
	}

	issueID, _ := result.LastInsertId()
	if err := s.addEvent(issueID, model.EventCreated, "", "", "", ""); err != nil {
		return "", fmt.Errorf("logging create event: %w", err)
	}

	return reference, nil
}

// GetIssue retrieves an issue by reference (full or partial match).
func (s *Store) GetIssue(reference string) (*model.Issue, error) {
	issue, err := s.getByExactRef(reference)
	if err == nil {
		return issue, nil
	}

	// Try partial match: find most recent issue whose reference ends with the slug
	row := s.db.QueryRow(
		`SELECT id, reference, summary, description, priority, state, due_date, created_at, last_modified
		 FROM issues WHERE reference LIKE ? ORDER BY created_at DESC LIMIT 1`,
		"%-"+reference,
	)
	return scanIssue(row)
}

func (s *Store) getByExactRef(reference string) (*model.Issue, error) {
	row := s.db.QueryRow(
		`SELECT id, reference, summary, description, priority, state, due_date, created_at, last_modified
		 FROM issues WHERE reference = ?`,
		reference,
	)
	return scanIssue(row)
}

// ListIssues retrieves issues with optional filtering.
func (s *Store) ListIssues(stateFilter, priorityFilter string) ([]model.Issue, error) {
	query := "SELECT id, reference, summary, description, priority, state, due_date, created_at, last_modified FROM issues"
	var conditions []string
	var args []interface{}

	if stateFilter != "" {
		conditions = append(conditions, "state = ?")
		args = append(args, stateFilter)
	}
	if priorityFilter != "" {
		conditions = append(conditions, "priority = ?")
		args = append(args, priorityFilter)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY created_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var issues []model.Issue
	for rows.Next() {
		var issue model.Issue
		if err := rows.Scan(&issue.ID, &issue.Reference, &issue.Summary, &issue.Description,
			&issue.Priority, &issue.State, &issue.DueDate, &issue.CreatedAt, &issue.LastModified); err != nil {
			return nil, fmt.Errorf("scanning issue: %w", err)
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}

// MoveIssue transitions an issue to a new state.
func (s *Store) MoveIssue(reference, newState string) error {
	if !model.IsValidState(newState) {
		return fmt.Errorf("invalid state: %q", newState)
	}

	issue, err := s.GetIssue(reference)
	if err != nil {
		return fmt.Errorf("issue not found: %q", reference)
	}

	oldState := issue.State
	_, err = s.db.Exec(
		"UPDATE issues SET state = ?, last_modified = datetime('now') WHERE id = ?",
		newState, issue.ID,
	)
	if err != nil {
		return fmt.Errorf("updating state: %w", err)
	}

	return s.addEvent(issue.ID, model.EventTransition, oldState, newState, "state", "")
}

// AddComment adds a comment to an issue.
func (s *Store) AddComment(reference, text string) error {
	issue, err := s.GetIssue(reference)
	if err != nil {
		return fmt.Errorf("issue not found: %q", reference)
	}

	_, err = s.db.Exec(
		"UPDATE issues SET last_modified = datetime('now') WHERE id = ?",
		issue.ID,
	)
	if err != nil {
		return fmt.Errorf("updating last_modified: %w", err)
	}

	return s.addEvent(issue.ID, model.EventComment, "", "", "", text)
}

// EditIssue updates fields of an issue. Only non-empty values are updated.
func (s *Store) EditIssue(reference string, summary, description, priority, dueDate *string) error {
	issue, err := s.GetIssue(reference)
	if err != nil {
		return fmt.Errorf("issue not found: %q", reference)
	}

	if priority != nil && !model.IsValidPriority(*priority) {
		return fmt.Errorf("invalid priority: %q", *priority)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if summary != nil && *summary != issue.Summary {
		if _, err := tx.Exec("UPDATE issues SET summary = ?, last_modified = datetime('now') WHERE id = ?", *summary, issue.ID); err != nil {
			return err
		}
		_ = s.addEventTx(tx, issue.ID, model.EventModified, issue.Summary, *summary, "summary", "")
	}
	if description != nil && *description != issue.Description {
		if _, err := tx.Exec("UPDATE issues SET description = ?, last_modified = datetime('now') WHERE id = ?", *description, issue.ID); err != nil {
			return err
		}
		_ = s.addEventTx(tx, issue.ID, model.EventModified, issue.Description, *description, "description", "")
	}
	if priority != nil && *priority != issue.Priority {
		if _, err := tx.Exec("UPDATE issues SET priority = ?, last_modified = datetime('now') WHERE id = ?", *priority, issue.ID); err != nil {
			return err
		}
		_ = s.addEventTx(tx, issue.ID, model.EventModified, issue.Priority, *priority, "priority", "")
	}
	if dueDate != nil && *dueDate != issue.DueDate {
		if _, err := tx.Exec("UPDATE issues SET due_date = ?, last_modified = datetime('now') WHERE id = ?", *dueDate, issue.ID); err != nil {
			return err
		}
		_ = s.addEventTx(tx, issue.ID, model.EventModified, issue.DueDate, *dueDate, "due_date", "")
	}

	return tx.Commit()
}

// DeleteIssue removes an issue by reference.
func (s *Store) DeleteIssue(reference string) error {
	issue, err := s.GetIssue(reference)
	if err != nil {
		return fmt.Errorf("issue not found: %q", reference)
	}

	// Log deletion event before deleting (cascade will remove events too, so log it first conceptually)
	_ = s.addEvent(issue.ID, model.EventDeleted, "", "", "", "")

	_, err = s.db.Exec("DELETE FROM issues WHERE id = ?", issue.ID)
	if err != nil {
		return fmt.Errorf("deleting issue: %w", err)
	}
	return nil
}

// GetHistory retrieves all events for an issue.
func (s *Store) GetHistory(reference string) ([]model.Event, error) {
	issue, err := s.GetIssue(reference)
	if err != nil {
		return nil, fmt.Errorf("issue not found: %q", reference)
	}

	rows, err := s.db.Query(
		`SELECT id, issue_id, event_type, old_value, new_value, field_name, detail, created_at
		 FROM events WHERE issue_id = ? ORDER BY created_at ASC`,
		issue.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying events: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var events []model.Event
	for rows.Next() {
		var e model.Event
		if err := rows.Scan(&e.ID, &e.IssueID, &e.EventType, &e.OldValue, &e.NewValue,
			&e.FieldName, &e.Detail, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning event: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// addEvent inserts an event record.
func (s *Store) addEvent(issueID int64, eventType, oldValue, newValue, fieldName, detail string) error {
	_, err := s.db.Exec(
		`INSERT INTO events (issue_id, event_type, old_value, new_value, field_name, detail, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, datetime('now'))`,
		issueID, eventType, oldValue, newValue, fieldName, detail,
	)
	return err
}

// addEventTx inserts an event record within a transaction.
func (s *Store) addEventTx(tx *sql.Tx, issueID int64, eventType, oldValue, newValue, fieldName, detail string) error {
	_, err := tx.Exec(
		`INSERT INTO events (issue_id, event_type, old_value, new_value, field_name, detail, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, datetime('now'))`,
		issueID, eventType, oldValue, newValue, fieldName, detail,
	)
	return err
}

func scanIssue(row *sql.Row) (*model.Issue, error) {
	var issue model.Issue
	err := row.Scan(&issue.ID, &issue.Reference, &issue.Summary, &issue.Description,
		&issue.Priority, &issue.State, &issue.DueDate, &issue.CreatedAt, &issue.LastModified)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("issue not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scanning issue: %w", err)
	}
	return &issue, nil
}
