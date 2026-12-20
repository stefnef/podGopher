# Design

## Context

See `proposal.md` for the motivation and `specs/show-creation/spec.md` for the observable authorization contract. The web integration already has bearer authentication for user assignment, while show creation is handled through a web handler and an application service. The user model contains the individual `IsAdmin` flag; show roles are scoped to existing shows and do not establish application-wide administrator access.

## Goals / Non-Goals

**Goals:**
- Reuse the existing bearer-authentication adapter and carry its authenticated username from the HTTP handler into the show-creation use case.
- Keep administrator authorization in the application/domain layer, using the existing user lookup port and without importing web or persistence details into domain code.
- Ensure failed identity lookup, missing users, and non-administrator users cannot create or persist a show.

**Non-Goals:**
- Changing authentication or authorization for other endpoints.
- Replacing bearer-token validation or changing how administrator accounts are managed.
- Using show-scoped producer roles or configured Basic credentials to authorize show creation.

## Decisions

1. **Reuse bearer authentication at the web boundary.** Configure `POST /show` to use the same bearer authentication mechanism as user assignment. The handler passes the authenticated username to the create-show use case rather than interpreting the token or loading users itself. This avoids duplicating token validation and keeps HTTP concerns in the adapter; a separate token mechanism or handler-owned authorization check would split policy across layers.

2. **Authorize through the create-show use case and a user lookup port.** Extend the inbound create-show request with the authenticated username and inject the existing user lookup port into the service. Before checking or persisting the requested show, the service looks up that account and requires `IsAdmin`. This makes the policy part of the application operation and keeps the core independent of the concrete repository; checking producer roles or relying on the web layer alone would not represent the required global account policy.

3. **Fail closed on identity and lookup failures.** Missing identity, an unknown account, a non-administrator account, or a user lookup error must stop the use case before show persistence. Return the endpoint's forbidden response for authorization failures, including absent or invalid bearer credentials, as specified by the capability contract. No show repository write is allowed on these paths.

4. **Wire the existing user repository through the composition root.** Supply the user lookup dependency when constructing the show-creation service in `app/main.go`; keep repository construction and adapter wiring out of the service. Update constructor call sites and focused tests to use the new dependency.

5. **Use red-green-refactor for behavior changes.** Add a focused failing test for each authorization path before implementing it, then make the test pass and refactor while retaining existing successful show-creation behavior for administrators.

## Risks / Trade-offs

- [A user lookup outage prevents all show creation] → Fail closed and do not persist a show; keep the error path covered by a service test.
- [Bearer authentication may succeed while the corresponding account is missing or no longer has administrator privileges] → Re-check the account through the user lookup port for every creation request rather than trusting token validity alone.
- [Existing clients may rely on unauthenticated show creation] → Document the bearer requirement and forbidden responses in the show API description; clients must send an administrator's bearer token.

## Migration Plan

No data migration is required. Deploy the application with the new authorization check and update clients to send an administrator's bearer token. Roll back by reverting the endpoint-specific authentication and service authorization changes if deployment must be undone; no persisted data format changes are introduced.