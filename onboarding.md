# User Onboarding Plan

## Goal

Build a production-grade user onboarding flow using AWS Step Functions to learn:
- Standard Workflows (long-running, auditable)
- Callback pattern (`waitForTaskToken`) for async email verification
- Choice states and typed error handling
- Heartbeat timeouts for expiry
- Input/output filtering between states

---

## Event Trail

Two aggregate event streams run in parallel through onboarding.

### User Events
| Event | Emitted When |
|---|---|
| `UserRegistered` | User record created in step 1 |
| `VerificationEmailSent` | Email dispatched in step 2 |
| `UserEmailVerified` | User clicks verification link |
| `UserVerificationExpired` | 7-day wait times out |
| `UserActivated` | Final activation after verification |

### Account Events
| Event | Emitted When |
|---|---|
| `AccountCreated` | Account provisioned in step 1 (already exists) |
| `AccountActivated` | Account unlocked after email verification |

> Accounts start in a `pending` status and cannot be used (deposit/withdraw blocked)
> until the user verifies their email. `AccountActivated` lifts that restriction.

---

## State Machine

```
POST /onboarding
        │
        ▼
┌─────────────────────────────────────────┐
│  1. RegisterAndCreate (Lambda)          │
│                                         │
│  - Validate input                       │
│  - Check email not already taken        │
│  - Emit UserRegistered                  │
│  - Emit AccountCreated (pending)        │
│                                         │
│  Typed errors:                          │
│    EmailAlreadyTaken → 409 response     │
│    ValidationFailed  → 400 response     │
└──────────────────┬──────────────────────┘
                   │
        ╔══════════╧══════════╗
        ║   Account Trail     ║  AccountCreated visible in event store
        ║   User Trail        ║  UserRegistered visible in event store
        ╚══════════╤══════════╝
                   │
┌──────────────────▼──────────────────────┐
│  2. SendVerificationEmail (Lambda)      │
│                                         │
│  - Generate verification URL with       │
│    embedded taskToken                   │
│  - Send via SES (or mock)               │
│  - Emit VerificationEmailSent           │
└──────────────────┬──────────────────────┘
                   │
┌──────────────────▼──────────────────────┐
│  3. WaitForVerification                 │
│                                         │
│  Type: waitForTaskToken                 │
│  HeartbeatTimeout: 7 days              │
│                                         │
│  Execution pauses here until either:   │
│   a) User clicks link → SendTaskSuccess │
│   b) 7 days pass     → HeartbeatTimeout │
└──────────┬───────────────────┬──────────┘
     (success)             (timeout)
           │                   │
┌──────────▼──────────┐  ┌─────▼───────────────────┐
│  4. VerifyEmail     │  │  5. ExpireUser           │
│     (Lambda)        │  │     (Lambda)             │
│                     │  │                          │
│  - Emit             │  │  - Emit                  │
│    UserEmailVerified│  │    UserVerificationExpired│
└──────────┬──────────┘  └──────────────────────────┘
           │
┌──────────▼──────────────────────────────┐
│  6. ActivateUser (Lambda)               │
│                                         │
│  - Emit UserActivated                   │
│  - Emit AccountActivated                │
│                                         │
│  Account is now fully operational       │
└─────────────────────────────────────────┘
```

---

## Domain Model

### User Aggregate (`internal/domain/user/`)

**States:** `pending_verification` → `verified` → `active` (or `expired`)

**Commands:**
- `RegisterUser` — email, name, password hash
- `VerifyEmail` — token
- `ActivateUser` — accountId
- `ExpireVerification` — no fields

**Events:**
- `UserRegistered` — userId, email, name, createdAt
- `VerificationEmailSent` — email, expiresAt
- `UserEmailVerified` — verifiedAt
- `UserVerificationExpired` — expiredAt
- `UserActivated` — accountId, activatedAt

### Account Changes

Add `AccountActivated` event to the existing Account aggregate.
Account commands gain a `status` field: `pending | active`.
Deposit/Withdraw commands return `AccountNotActive` error when status is `pending`.

---

## Email Sender Interface

```go
// internal/infrastructure/email/sender.go
type EmailSender interface {
    SendVerificationEmail(to, name, verificationURL string) error
}
```

Two implementations:
- `SESEmailSender` — real AWS SES, reads `FROM_EMAIL` env var
- `MockEmailSender` — captures last sent email in memory, no network call

Wired via `EMAIL_PROVIDER=ses|mock` environment variable.

---

## New Files

```
internal/
  domain/
    user/
      user.go           # User aggregate
      events.go         # 5 user events
      commands.go       # 4 user commands
      errors.go         # EmailAlreadyTaken, UserNotFound, etc.
  application/
    user_service.go     # Register, VerifyEmail, Activate, Expire
  infrastructure/
    email/
      sender.go         # EmailSender interface
      ses.go            # SESEmailSender
      mock.go           # MockEmailSender

cmd/lambda/
  onboarding/
    main.go             # Step Functions task Lambda (routes by task name)
    tasks/
      register.go       # Step 1 — RegisterAndCreate
      send_email.go     # Step 2 — SendVerificationEmail
      verify.go         # Step 4 — VerifyEmail
      activate.go       # Step 6 — ActivateUser
      expire.go         # Step 5 — ExpireUser
  verify/
    main.go             # GET /verify?token= (API Gateway → calls SendTaskSuccess)

infrastructure/lib/
  onboarding-stack.ts   # Step Functions + Lambdas + SES CDK
```

---

## API

```
POST /onboarding                    Start onboarding, kicks off Step Functions execution
GET  /verify?token={taskToken}      Email link lands here, resumes Step Functions
GET  /users/{id}                    Get user status
```

---

## CDK Infrastructure (`onboarding-stack.ts`)

- Step Functions Standard Workflow state machine
- Two Lambda functions (onboarding tasks + verify endpoint)
- SES email identity (domain or single address)
- IAM: Lambda → `states:SendTaskSuccess`, `states:SendTaskFailure`
- API Gateway routes wired to both Lambdas
- Environment variables: `EMAIL_PROVIDER`, `FROM_EMAIL`, `VERIFY_BASE_URL`

---

## Testing Strategy

| Layer | Approach |
|---|---|
| User aggregate | Pure unit tests, no infrastructure |
| UserService | Unit tests with in-memory event store |
| Email sending | MockEmailSender — assert URL contains taskToken |
| Step Functions flow | AWS SDK local emulator or integration test against real state machine |
| Verify endpoint | Unit test — mock `states:SendTaskSuccess` call |

---

## Implementation Order

1. `AccountActivated` event + `pending` status on Account aggregate
2. User domain model (aggregate, events, commands, errors)
3. UserService (application layer)
4. EmailSender interface + SES + Mock implementations
5. Lambda handlers (onboarding tasks + verify endpoint)
6. CDK `OnboardingStack` (Step Functions state machine + infra)
7. Wire into API Gateway
8. Integration test — full onboarding flow end to end
