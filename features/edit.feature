Feature: Edit an issue
  As a user
  I want to edit issue fields
  So that I can update information as things change

  Background:
    Given an issue exists with summary "Original summary" and description "Original description" and priority "low"

  Scenario: Edit the priority
    When I run "kanban edit original-summary --priority high"
    Then the command should succeed
    And the issue "original-summary" should have priority "high"

  Scenario: Edit the description
    When I run "kanban edit original-summary --description 'Updated description'"
    Then the command should succeed
    And the issue "original-summary" should have description "Updated description"

  Scenario: Edit the due date
    When I run "kanban edit original-summary --due 2026-05-01"
    Then the command should succeed

  Scenario: Edit the summary
    When I run "kanban edit original-summary --summary 'New summary'"
    Then the command should succeed
    And the output should contain "New summary"

  Scenario: Edit logs a modified event
    When I run "kanban edit original-summary --priority critical"
    Then the issue "original-summary" should have a "modified" event in its history

  Scenario: Edit with invalid priority fails
    When I run "kanban edit original-summary --priority urgent"
    Then the command should fail
    And the output should contain "invalid priority"

  Scenario: Edit a non-existent issue fails
    When I run "kanban edit nonexistent-issue --priority high"
    Then the command should fail
    And the output should contain "issue not found"
