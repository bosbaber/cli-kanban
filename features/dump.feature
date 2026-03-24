Feature: Dump
  As a user
  I want to dump my database contents
  So that I can inspect or export my data

  Scenario: Dump an empty database as SQL
    When I run "kanban dump"
    Then the command should succeed
    And the output should contain "CREATE TABLE"

  Scenario: Dump database with issues as SQL
    Given an issue exists with summary "Dump test issue"
    When I run "kanban dump"
    Then the command should succeed
    And the output should contain "CREATE TABLE"
    And the output should contain "INSERT INTO issues"
    And the output should contain "Dump test issue"

  Scenario: Dump database as JSON
    Given an issue exists with summary "JSON dump test"
    When I run "kanban dump --json"
    Then the command should succeed
    And the output should be valid JSON
    And the output should contain "JSON dump test"

  Scenario: Dump empty database as JSON
    When I run "kanban dump --json"
    Then the command should succeed
    And the output should be valid JSON
