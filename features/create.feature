Feature: Create an issue
  As a user
  I want to create issues on my kanban board
  So that I can track work items

  Scenario: Create a basic issue with only a summary
    When I create an issue with summary "Fix the login bug"
    Then the command should succeed
    And the output should contain a reference starting with "2026-03-24-fix-the-login-bug"
    And the issue "fix-the-login-bug" should exist with state "backlog"
    And the issue "fix-the-login-bug" should have priority "medium"

  Scenario: Create an issue with all options
    When I create an issue with summary "Deploy to prod" and options "--description 'Full deploy to production' --priority high --due 2026-04-01 --state todo"
    Then the command should succeed
    And the issue "deploy-to-prod" should exist with state "todo"
    And the issue "deploy-to-prod" should have priority "high"
    And the issue "deploy-to-prod" should have description "Full deploy to production"

  Scenario: Create an issue with special characters in summary
    When I create an issue with summary "Fix bug #123 & re-test!!!"
    Then the command should succeed
    And the output should contain a reference starting with "2026-03-24-fix-bug-123-re-test"

  Scenario: Create duplicate summaries on the same day gets a suffix
    When I create an issue with summary "Do the thing"
    And I create an issue with summary "Do the thing"
    Then the command should succeed
    And an issue with reference containing "do-the-thing-2" should exist

  Scenario: Create an issue with invalid priority fails
    When I create an issue with summary "Bad priority" and options "--priority urgent"
    Then the command should fail
    And the output should contain "invalid priority"

  Scenario: Create an issue with invalid state fails
    When I create an issue with summary "Bad state" and options "--state review"
    Then the command should fail
    And the output should contain "invalid state"

  Scenario: Creating an issue logs a created event
    When I create an issue with summary "Track this"
    Then the issue "track-this" should have a "created" event in its history
