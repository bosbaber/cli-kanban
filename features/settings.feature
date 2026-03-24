Feature: Settings
  As a user
  I want to view my configuration
  So that I can understand where my data is stored

  Scenario: View settings
    Given a file-based database
    When I run "kanban settings"
    Then the command should succeed
    And the output should contain "Database:"
    And the output should contain "Backups:"
    And the output should contain "DB Size:"

  Scenario: View settings as JSON
    Given a file-based database
    When I run "kanban settings --json"
    Then the command should succeed
    And the output should be valid JSON
    And the output should contain "database"
    And the output should contain "backup_dir"
