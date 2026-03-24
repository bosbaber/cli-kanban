Feature: Comment on an issue
  As a user
  I want to add comments to issues
  So that I can record notes and context

  Background:
    Given an issue exists with summary "Investigate crash"

  Scenario: Add a comment to an issue
    When I run "kanban comment investigate-crash 'Found the root cause in auth module'"
    Then the command should succeed
    And the output should contain "Comment added"

  Scenario: Comment appears in issue history
    When I run "kanban comment investigate-crash 'First comment'"
    And I run "kanban history investigate-crash"
    Then the output should contain "First comment"
    And the output should contain "comment"

  Scenario: Multiple comments are preserved in order
    When I run "kanban comment investigate-crash 'Comment one'"
    And I run "kanban comment investigate-crash 'Comment two'"
    And I run "kanban history investigate-crash"
    Then the output should contain "Comment one"
    And the output should contain "Comment two"

  Scenario: Comment on a non-existent issue fails
    When I run "kanban comment nonexistent-issue 'This should fail'"
    Then the command should fail
    And the output should contain "issue not found"
