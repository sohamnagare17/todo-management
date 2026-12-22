@infra
Feature: Operations
  Each service reports that it is alive, so the platform can restart it when it is not.

  Scenario Outline: A service reports that it is alive
    When the <service> service health is checked
    Then the response status is 200

    Examples:
      | service |
      | auth    |
      | todo    |
