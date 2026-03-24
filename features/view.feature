Feature: View an issue
  As a user
  I want to view the details of a specific issue
  So that I can see its full information

  Background:
    Given an issue exists with summary "Fix the login bug" and description "Users cannot log in with SSO"

  Scenario: View an issue by full reference
    When I view the issue by its full reference
    Then the command should succeed
    And the output should contain "Fix the login bug"
    And the output should contain "Users cannot log in with SSO"
    And the output should contain "backlog"
    And the output should contain "medium"

  Scenario: View an issue by partial reference
    When I run "kanban view fix-the-login-bug"
    Then the command should succeed
    And the output should contain "Fix the login bug"

  Scenario: View an issue with JSON output
    When I view the issue by its full reference with "--json"
    Then the command should succeed
    And the output should be valid JSON

  Scenario: View a non-existent issue
    When I run "kanban view nonexistent-issue"
    Then the command should fail
    And the output should contain "issue not found"
