Feature: Move an issue between states
  As a user
  I want to move issues between kanban states
  So that I can track progress

  Background:
    Given an issue exists with summary "Build feature X" and state "backlog"

  Scenario: Move an issue to todo
    When I run "kanban move build-feature-x todo"
    Then the command should succeed
    And the issue "build-feature-x" should exist with state "todo"

  Scenario: Move an issue to inprogress
    When I run "kanban move build-feature-x inprogress"
    Then the command should succeed
    And the issue "build-feature-x" should exist with state "inprogress"

  Scenario: Move an issue to done
    When I run "kanban move build-feature-x done"
    Then the command should succeed
    And the issue "build-feature-x" should exist with state "done"

  Scenario: Move logs a transition event
    When I run "kanban move build-feature-x todo"
    Then the issue "build-feature-x" should have a "transition" event in its history

  Scenario: Move to an invalid state fails
    When I run "kanban move build-feature-x review"
    Then the command should fail
    And the output should contain "invalid state"

  Scenario: Move a non-existent issue fails
    When I run "kanban move nonexistent-issue todo"
    Then the command should fail
    And the output should contain "issue not found"
