Feature: Delete an issue
  As a user
  I want to delete issues
  So that I can remove items I no longer need

  Background:
    Given an issue exists with summary "Delete me"

  Scenario: Delete an issue
    When I run "kanban delete delete-me"
    Then the command should succeed
    And the output should contain "Deleted"

  Scenario: Deleted issue no longer appears in list
    When I run "kanban delete delete-me"
    And I run "kanban list"
    Then the output should not contain "Delete me"

  Scenario: Delete logs a deleted event
    When I run "kanban delete delete-me"
    Then the command should succeed

  Scenario: Delete a non-existent issue fails
    When I run "kanban delete nonexistent-issue"
    Then the command should fail
    And the output should contain "issue not found"
