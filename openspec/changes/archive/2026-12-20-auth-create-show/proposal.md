# Proposal

## Why

Show creation currently has no authorization check, allowing unauthenticated or unauthorized callers to create shows. Restricting it to authenticated administrators protects this application-wide operation.

## What Changes

- **BREAKING**: Require a valid bearer token for `POST /show`, using the same authentication mechanism as user assignment.
- Allow show creation only when the authenticated user's individual account has `IsAdmin` set to true; a producer role alone does not grant access.
- Reject missing or invalid bearer tokens and non-admin users with HTTP 403. Do not use the configured Basic authentication credential for this operation.

## Capabilities

### New Capabilities

- `show-creation`: Creation of shows, including authorization of the requesting user.

### Modified Capabilities

None.

## Impact

- Changes the authorization contract of `POST /show`; clients must supply an administrator's bearer token.
- Affects the show creation handler and its authorization flow, user lookup, API documentation, and associated tests.