# Switchboard status and state vocabulary

**Status:** Proposed cross-product presentation contract.

## 1. Keep independent dimensions separate
Do not compress distinct conditions into one badge or status word.

| Dimension | Values/examples | Meaning |
|---|---|---|
| Authority | authoritative, derived, external reference, projection | Which source owns the information |
| Freshness | current, stale, missing, inaccessible, offline, unknown | Whether observed content matches the declared source state |
| Knowledge state | Extracted, Proposed, Verified, Decided | Review/decision lifecycle, not freshness |
| Session state | Requested, Resolving, Preparing, Ready, Running, Waiting, Stopping, Capturing, Completed, Failed, Cancelled, Interrupted | Agent execution lifecycle |
| Permission | allowed, denied, expired, revoked | Policy decision |
| Enforcement | enforced, partly enforced, declared-only, unavailable, not tested | Whether a technical boundary is proven |
| Submission | quarantined, validating, ready for review, approved, rejected, stale, applying, applied, failed | Output acceptance lifecycle |
| Backup | covered, stale, excluded, failed, not configured | Recovery coverage |

## 2. User-facing explanation
Every non-normal state provides what is known, what is not known, last observed/verified time where relevant, whether work can continue safely, and required next action or reason no action is needed.

Avoid green “safe” labels for a policy declaration without enforcement evidence. A permission allowed result is not proof that the OS enforced it. A successful process is not proof the output was accepted.

## 3. Staleness
Stale means source may have changed since the derived result was produced. Missing means source path/identity is not currently found. Inaccessible means the source exists or may exist but access is denied. Offline means a declared device/location is unavailable. Unknown means no reliable observation exists. These states are not interchangeable.

## 4. Acceptance
Usability tests confirm users can distinguish source authority, freshness, knowledge review state, permission decision, technical enforcement and submission acceptance without interpreting them as one status.
