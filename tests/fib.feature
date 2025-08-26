Feature: get numbers of the fibonacci sequence

    Scenario: Error for negative numbers
        Given the input -1
        When we call fibonacci function
        Then the response is an error

    Scenario: Successful request
        Given the input 5
        When we call fibonacci function
        Then the response is 5

    Scenario: Successful request 2
        Given the input 8
        When we call fibonacci function
        Then the response is 21
