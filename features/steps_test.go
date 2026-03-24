package features

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bosbaber/cli-kanban/cmd"
	"github.com/bosbaber/cli-kanban/internal/db"
	"github.com/bosbaber/cli-kanban/internal/store"
	"github.com/cucumber/godog"
)

type testContext struct {
	store      *store.Store
	output     string
	exitCode   int
	lastRef    string
	database   interface{ Close() error }
	tempDir    string
	lastBackup string
}

var tc *testContext

func setupTestContext() {
	database, err := db.OpenInMemory()
	if err != nil {
		panic(fmt.Sprintf("failed to open in-memory db: %v", err))
	}

	s := store.New(database)
	cmd.SetStore(s)
	cmd.SetDB(database)

	tc = &testContext{
		store:    s,
		database: database,
	}
}

func runCLI(command string) {
	args := parseArgs(command)

	rootCmd := cmd.GetRootCmd()
	cmd.ResetFlags()

	// Reset command state for re-execution
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)

	// Disable the PersistentPreRunE since we set store manually
	err := rootCmd.Execute()
	if err != nil {
		tc.exitCode = 1
		tc.output = buf.String()
		if tc.output == "" {
			tc.output = err.Error()
		}
	} else {
		tc.exitCode = 0
		tc.output = buf.String()
	}
}

// parseArgs splits a command string into args, handling quoted strings.
func parseArgs(command string) []string {
	// Remove "kanban " prefix if present
	command = strings.TrimPrefix(command, "kanban ")

	var args []string
	var current strings.Builder
	inSingle := false
	inDouble := false

	for i := 0; i < len(command); i++ {
		ch := command[i]
		switch {
		case ch == '\'' && !inDouble:
			inSingle = !inSingle
		case ch == '"' && !inSingle:
			inDouble = !inDouble
		case ch == ' ' && !inSingle && !inDouble:
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(ch)
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}

// Step definitions

func iCreateAnIssueWithSummary(ctx context.Context, summary string) (context.Context, error) {
	runCLI(fmt.Sprintf(`kanban create "%s"`, summary))
	// Extract reference from output
	if strings.Contains(tc.output, "reference") {
		parts := strings.Split(strings.TrimSpace(tc.output), " ")
		tc.lastRef = parts[len(parts)-1]
	}
	return ctx, nil
}

func iCreateAnIssueWithSummaryAndOptions(ctx context.Context, summary, options string) (context.Context, error) {
	runCLI(fmt.Sprintf(`kanban create "%s" %s`, summary, options))
	if strings.Contains(tc.output, "reference") {
		parts := strings.Split(strings.TrimSpace(tc.output), " ")
		tc.lastRef = parts[len(parts)-1]
	}
	return ctx, nil
}

func iRun(ctx context.Context, command string) (context.Context, error) {
	runCLI(command)
	return ctx, nil
}

func theCommandShouldSucceed(ctx context.Context) (context.Context, error) {
	if tc.exitCode != 0 {
		return ctx, fmt.Errorf("expected success but got exit code %d, output: %s", tc.exitCode, tc.output)
	}
	return ctx, nil
}

func theCommandShouldFail(ctx context.Context) (context.Context, error) {
	if tc.exitCode == 0 {
		return ctx, fmt.Errorf("expected failure but command succeeded, output: %s", tc.output)
	}
	return ctx, nil
}

func theOutputShouldContainReferenceStartingWith(ctx context.Context, prefix string) (context.Context, error) {
	if !strings.Contains(tc.output, prefix) {
		return ctx, fmt.Errorf("output %q doesn't contain reference starting with %q", tc.output, prefix)
	}
	return ctx, nil
}

func theOutputShouldContain(ctx context.Context, expected string) (context.Context, error) {
	if !strings.Contains(tc.output, expected) {
		return ctx, fmt.Errorf("output %q doesn't contain %q", tc.output, expected)
	}
	return ctx, nil
}

func theOutputShouldNotContain(ctx context.Context, expected string) (context.Context, error) {
	if strings.Contains(tc.output, expected) {
		return ctx, fmt.Errorf("output %q should not contain %q", tc.output, expected)
	}
	return ctx, nil
}

func theOutputShouldBeValidJSON(ctx context.Context) (context.Context, error) {
	var js json.RawMessage
	if err := json.Unmarshal([]byte(strings.TrimSpace(tc.output)), &js); err != nil {
		return ctx, fmt.Errorf("output is not valid JSON: %s\nerror: %v", tc.output, err)
	}
	return ctx, nil
}

func theIssueShouldExistWithState(ctx context.Context, slug, state string) (context.Context, error) {
	issue, err := tc.store.GetIssue(slug)
	if err != nil {
		return ctx, fmt.Errorf("issue %q not found: %v", slug, err)
	}
	if issue.State != state {
		return ctx, fmt.Errorf("issue state = %q, want %q", issue.State, state)
	}
	return ctx, nil
}

func theIssueShouldHavePriority(ctx context.Context, slug, priority string) (context.Context, error) {
	issue, err := tc.store.GetIssue(slug)
	if err != nil {
		return ctx, fmt.Errorf("issue %q not found: %v", slug, err)
	}
	if issue.Priority != priority {
		return ctx, fmt.Errorf("issue priority = %q, want %q", issue.Priority, priority)
	}
	return ctx, nil
}

func theIssueShouldHaveDescription(ctx context.Context, slug, description string) (context.Context, error) {
	issue, err := tc.store.GetIssue(slug)
	if err != nil {
		return ctx, fmt.Errorf("issue %q not found: %v", slug, err)
	}
	if issue.Description != description {
		return ctx, fmt.Errorf("issue description = %q, want %q", issue.Description, description)
	}
	return ctx, nil
}

func anIssueWithReferenceContainingShouldExist(ctx context.Context, slug string) (context.Context, error) {
	issue, err := tc.store.GetIssue(slug)
	if err != nil {
		return ctx, fmt.Errorf("issue with slug %q not found: %v", slug, err)
	}
	if !strings.Contains(issue.Reference, slug) {
		return ctx, fmt.Errorf("reference %q doesn't contain %q", issue.Reference, slug)
	}
	return ctx, nil
}

func theIssueShouldHaveEventInHistory(ctx context.Context, slug, eventType string) (context.Context, error) {
	events, err := tc.store.GetHistory(slug)
	if err != nil {
		return ctx, fmt.Errorf("getting history for %q: %v", slug, err)
	}
	for _, e := range events {
		if e.EventType == eventType {
			return ctx, nil
		}
	}
	return ctx, fmt.Errorf("no %q event found in history for %q", eventType, slug)
}

func theFollowingIssuesExist(ctx context.Context, table *godog.Table) (context.Context, error) {
	for i, row := range table.Rows {
		if i == 0 { // header
			continue
		}
		summary := row.Cells[0].Value
		state := row.Cells[1].Value
		priority := row.Cells[2].Value
		if _, err := tc.store.CreateIssue(summary, "", priority, state, ""); err != nil {
			return ctx, fmt.Errorf("creating issue %q: %v", summary, err)
		}
	}
	return ctx, nil
}

func anIssueExistsWithSummaryAndDescription(ctx context.Context, summary, description string) (context.Context, error) {
	ref, err := tc.store.CreateIssue(summary, description, "medium", "backlog", "")
	if err != nil {
		return ctx, fmt.Errorf("creating issue: %v", err)
	}
	tc.lastRef = ref
	return ctx, nil
}

func anIssueExistsWithSummaryAndState(ctx context.Context, summary, state string) (context.Context, error) {
	ref, err := tc.store.CreateIssue(summary, "", "medium", state, "")
	if err != nil {
		return ctx, fmt.Errorf("creating issue: %v", err)
	}
	tc.lastRef = ref
	return ctx, nil
}

func anIssueExistsWithSummary(ctx context.Context, summary string) (context.Context, error) {
	ref, err := tc.store.CreateIssue(summary, "", "medium", "backlog", "")
	if err != nil {
		return ctx, fmt.Errorf("creating issue: %v", err)
	}
	tc.lastRef = ref
	return ctx, nil
}

func anIssueExistsWithSummaryDescriptionAndPriority(ctx context.Context, summary, description, priority string) (context.Context, error) {
	ref, err := tc.store.CreateIssue(summary, description, priority, "backlog", "")
	if err != nil {
		return ctx, fmt.Errorf("creating issue: %v", err)
	}
	tc.lastRef = ref
	return ctx, nil
}

func theDatabaseIsEmpty(ctx context.Context) (context.Context, error) {
	// Re-initialize with fresh DB
	setupTestContext()
	return ctx, nil
}

func iViewTheIssueByFullReference(ctx context.Context) (context.Context, error) {
	runCLI(fmt.Sprintf("kanban view %s", tc.lastRef))
	return ctx, nil
}

func iViewTheIssueByFullReferenceWithFlag(ctx context.Context, flag string) (context.Context, error) {
	runCLI(fmt.Sprintf("kanban view %s %s", tc.lastRef, flag))
	return ctx, nil
}

func setupFileTestContext() {
	// Close any existing DB
	if tc != nil && tc.database != nil {
		_ = tc.database.Close()
	}

	dir, err := os.MkdirTemp("", "kanban-test-*")
	if err != nil {
		panic(fmt.Sprintf("failed to create temp dir: %v", err))
	}

	dbPath := filepath.Join(dir, "kanban.db")
	database, err := db.Open(dbPath)
	if err != nil {
		panic(fmt.Sprintf("failed to open file db: %v", err))
	}

	s := store.New(database)
	cmd.SetStore(s)
	cmd.SetDB(database)
	cmd.SetDBPath(dbPath)

	tc = &testContext{
		store:    s,
		database: database,
		tempDir:  dir,
	}
}

func aFileBasedDatabase(ctx context.Context) (context.Context, error) {
	setupFileTestContext()
	return ctx, nil
}

func aBackupHasBeenCreated(ctx context.Context) (context.Context, error) {
	runCLI("kanban backup")
	if tc.exitCode != 0 {
		return ctx, fmt.Errorf("backup failed: %s", tc.output)
	}
	// Extract backup name from output "Backup created: XXXX.db"
	parts := strings.Split(strings.TrimSpace(tc.output), " ")
	tc.lastBackup = parts[len(parts)-1]
	return ctx, nil
}

func iRestoreFromTheLatestBackup(ctx context.Context) (context.Context, error) {
	if tc.lastBackup == "" {
		return ctx, fmt.Errorf("no backup has been created yet")
	}
	runCLI(fmt.Sprintf("kanban restore %s", tc.lastBackup))
	return ctx, nil
}

func iRestoreFromTheLatestBackupWithFlag(ctx context.Context, flag string) (context.Context, error) {
	if tc.lastBackup == "" {
		return ctx, fmt.Errorf("no backup has been created yet")
	}
	runCLI(fmt.Sprintf("kanban restore %s %s", tc.lastBackup, flag))
	return ctx, nil
}

func InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		setupTestContext()
		return ctx, nil
	})

	ctx.After(func(ctx context.Context, sc *godog.Scenario, err error) (context.Context, error) {
		if tc != nil {
			if tc.database != nil {
				_ = tc.database.Close()
			}
			if tc.tempDir != "" {
				_ = os.RemoveAll(tc.tempDir)
			}
		}
		return ctx, nil
	})

	// Create steps
	ctx.Step(`^I create an issue with summary "([^"]*)"$`, iCreateAnIssueWithSummary)
	ctx.Step(`^I create an issue with summary "([^"]*)" and options "([^"]*)"$`, iCreateAnIssueWithSummaryAndOptions)

	// General run step
	ctx.Step(`^I run "([^"]*)"$`, iRun)

	// Assertion steps
	ctx.Step(`^the command should succeed$`, theCommandShouldSucceed)
	ctx.Step(`^the command should fail$`, theCommandShouldFail)
	ctx.Step(`^the output should contain a reference starting with "([^"]*)"$`, theOutputShouldContainReferenceStartingWith)
	ctx.Step(`^the output should contain "([^"]*)"$`, theOutputShouldContain)
	ctx.Step(`^the output should not contain "([^"]*)"$`, theOutputShouldNotContain)
	ctx.Step(`^the output should be valid JSON$`, theOutputShouldBeValidJSON)

	// Issue state checks
	ctx.Step(`^the issue "([^"]*)" should exist with state "([^"]*)"$`, theIssueShouldExistWithState)
	ctx.Step(`^the issue "([^"]*)" should have priority "([^"]*)"$`, theIssueShouldHavePriority)
	ctx.Step(`^the issue "([^"]*)" should have description "([^"]*)"$`, theIssueShouldHaveDescription)
	ctx.Step(`^an issue with reference containing "([^"]*)" should exist$`, anIssueWithReferenceContainingShouldExist)
	ctx.Step(`^the issue "([^"]*)" should have a "([^"]*)" event in its history$`, theIssueShouldHaveEventInHistory)

	// Background / setup steps
	ctx.Step(`^the following issues exist:$`, theFollowingIssuesExist)
	ctx.Step(`^an issue exists with summary "([^"]*)" and description "([^"]*)"$`, anIssueExistsWithSummaryAndDescription)
	ctx.Step(`^an issue exists with summary "([^"]*)" and state "([^"]*)"$`, anIssueExistsWithSummaryAndState)
	ctx.Step(`^an issue exists with summary "([^"]*)"$`, anIssueExistsWithSummary)
	ctx.Step(`^an issue exists with summary "([^"]*)" and description "([^"]*)" and priority "([^"]*)"$`, anIssueExistsWithSummaryDescriptionAndPriority)
	ctx.Step(`^the database is empty$`, theDatabaseIsEmpty)

	// View steps
	ctx.Step(`^I view the issue by its full reference$`, iViewTheIssueByFullReference)
	ctx.Step(`^I view the issue by its full reference with "([^"]*)"$`, iViewTheIssueByFullReferenceWithFlag)

	// File-based database / backup / restore steps
	ctx.Step(`^a file-based database$`, aFileBasedDatabase)
	ctx.Step(`^a backup has been created$`, aBackupHasBeenCreated)
	ctx.Step(`^I restore from the latest backup$`, iRestoreFromTheLatestBackup)
	ctx.Step(`^I restore from the latest backup with "([^"]*)"$`, iRestoreFromTheLatestBackupWithFlag)
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"."},
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, failed to run feature tests")
	}
}

// TestMain sets CLI_KANBAN_DB to a temp directory so tests never touch ~/.cli-kanban.
func TestMain(m *testing.M) {
	tmpDir, err := os.MkdirTemp("", "kanban-e2e-*")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()
	_ = os.Setenv("CLI_KANBAN_DB", filepath.Join(tmpDir, "kanban.db"))
	os.Exit(m.Run())
}
