Feature: View issue history
  As a user
  I want to see the history of an issue
  So that I can understand what happened and when

  Background:
    Given an issue exists with summary "Track history"

  Scenario: New issue has a created event
    When I run "kanban history track-history"
    Then the command should succeed
    And the output should contain "created"

  Scenario: History shows state transitions
    When I run "kanban move track-history todo"
    And I run "kanban move track-history inprogress"
    And I run "kanban history track-history"
    Then the output should contain "transition"
    And the output should contain "backlog"
    And the output should contain "todo"
    And the output should contain "inprogress"

  Scenario: History shows edits
    When I run "kanban edit track-history --priority high"
    And I run "kanban history track-history"
    Then the output should contain "modified"
    And the output should contain "priority"

  Scenario: History shows comments
    When I run "kanban comment track-history 'A note about this issue'"
    And I run "kanban history track-history"
    Then the output should contain "comment"
    And the output should contain "A note about this issue"

  Scenario: History with JSON output
    When I run "kanban history track-history --json"
    Then the command should succeed
    And the output should be valid JSON

  Scenario: History of non-existent issue fails
    When I run "kanban history nonexistent-issue"
    Then the command should fail
    And the output should contain "issue not found"
