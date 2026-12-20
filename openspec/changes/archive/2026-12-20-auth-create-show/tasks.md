# Tasks

## 1. Core authorization

- [x] 1.1 Add create-show service tests for administrator success, non-administrator denial, missing or unknown username, and user lookup errors; assert denied paths do not save a show and confirm the focused tests fail before implementation.
- [x] 1.2 Pass the authenticated username into the create-show use case and authorize through the existing user lookup port before any show persistence; verify the focused service tests pass.

## 2. Web authentication and API contract

- [x] 2.1 Add handler and route-level tests for missing identity, rejected bearer credentials, administrator success, and forbidden responses; confirm the relevant tests expose the missing authorization behavior before implementation.
- [x] 2.2 Protect `POST /show` with the existing bearer authentication, pass the authenticated username to the use case, and map denied creation to HTTP 403; verify the handler and route tests pass.
- [x] 2.3 Document bearer authorization and forbidden responses for show creation in `app/integration/web/api/path/show.yaml`; verify the OpenAPI definition reflects the endpoint contract.

## 3. Wiring and validation

- [x] 3.1 Inject the existing user repository into the create-show service from `app/main.go` and update constructor callers; verify the application packages compile and their targeted tests pass.
- [x] 3.2 Run the complete Go test suite and strict OpenSpec validation for `auth-create-show`; verify both commands succeed.