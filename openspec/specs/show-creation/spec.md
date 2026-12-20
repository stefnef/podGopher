# show-creation Specification

## Purpose

Defines the behavior for creating shows and the authorization required to perform this application-wide operation.

## Requirements

### Requirement: Show creation requires an administrator bearer identity
The system SHALL allow show creation only for a user authenticated with a valid bearer token whose individual account is marked as an administrator.

#### Scenario: Administrator creates a show
- **WHEN** a user with a valid bearer token has an account marked as an administrator and submits a valid show creation request
- **THEN** the system creates the show

#### Scenario: Non-administrator cannot create a show
- **WHEN** a user with a valid bearer token has an account not marked as an administrator and submits a valid show creation request
- **THEN** the system rejects the request with HTTP 403 and does not create the show

#### Scenario: Missing or invalid bearer token
- **WHEN** a request to create a show has no bearer token or an invalid bearer token
- **THEN** the system rejects the request with HTTP 403 and does not create the show

#### Scenario: Authenticated user account cannot be found
- **WHEN** a request has a valid bearer token but the corresponding user account cannot be found
- **THEN** the system rejects the request with HTTP 403 and does not create the show
