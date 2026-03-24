Feature: Backup and Restore
  As a user
  I want to backup and restore my database
  So that I can protect my data

  Scenario: Create a backup
    Given a file-based database
    And an issue exists with summary "Backup test"
    When I run "kanban backup"
    Then the command should succeed
    And the output should contain "Backup created:"

  Scenario: Create a backup with JSON output
    Given a file-based database
    And an issue exists with summary "Backup test"
    When I run "kanban backup --json"
    Then the command should succeed
    And the output should be valid JSON
    And the output should contain "backup"

  Scenario: List backups when none exist
    Given a file-based database
    When I run "kanban list-backups"
    Then the command should succeed
    And the output should contain "No backups found"

  Scenario: List backups after creating one
    Given a file-based database
    And a backup has been created
    When I run "kanban list-backups"
    Then the command should succeed
    And the output should contain ".db"
    And the output should contain "bytes"

  Scenario: List backups as JSON
    Given a file-based database
    And a backup has been created
    When I run "kanban list-backups --json"
    Then the command should succeed
    And the output should be valid JSON

  Scenario: Restore from a backup
    Given a file-based database
    And an issue exists with summary "Before backup"
    And a backup has been created
    When I restore from the latest backup
    Then the command should succeed
    And the output should contain "Restored from backup:"

  Scenario: Restore from a non-existent backup
    Given a file-based database
    When I run "kanban restore nonexistent.db"
    Then the command should fail
    And the output should contain "not found"

  Scenario: Restore with JSON output
    Given a file-based database
    And an issue exists with summary "JSON restore test"
    And a backup has been created
    When I restore from the latest backup with "--json"
    Then the command should succeed
    And the output should be valid JSON
    And the output should contain "restored"
