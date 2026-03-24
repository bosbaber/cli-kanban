Feature: List issues
  As a user
  I want to list issues on my kanban board
  So that I can see an overview of my work

  Background:
    Given the following issues exist:
      | summary         | state      | priority |
      | Write docs      | todo       | low      |
      | Fix login       | inprogress | high     |
      | Deploy app      | done       | medium   |
      | Design API      | backlog    | critical |

  Scenario: List all issues
    When I run "kanban list"
    Then the command should succeed
    And the output should contain "Write docs"
    And the output should contain "Fix login"
    And the output should contain "Deploy app"
    And the output should contain "Design API"

  Scenario: Filter issues by state
    When I run "kanban list --state todo"
    Then the command should succeed
    And the output should contain "Write docs"
    And the output should not contain "Fix login"

  Scenario: Filter issues by priority
    When I run "kanban list --priority high"
    Then the command should succeed
    And the output should contain "Fix login"
    And the output should not contain "Write docs"

  Scenario: List issues with JSON output
    When I run "kanban list --json"
    Then the command should succeed
    And the output should be valid JSON

  Scenario: List issues when none exist
    Given the database is empty
    When I run "kanban list"
    Then the command should succeed
    And the output should contain "No issues found"
