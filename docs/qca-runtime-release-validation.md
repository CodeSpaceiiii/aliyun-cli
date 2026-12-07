# Managed runtime release validation checklist

Validation identifier: `qca-official-045-20261207`

This document is a generic operational acceptance checklist for validating a managed runtime release. It describes the evidence an operator should collect; it does not document product features beyond the behaviours listed here, and it does not require a browser session, business end-to-end suites, or the creation of cloud resources.

## 1. Manager connected versus admission ready

Treat transport connectivity and task admission as two separate states.

- **Manager connected** means the manager-to-runtime channel is established: the runtime is reachable and can exchange control messages. It does not mean the runtime is allowed to execute work.
- **Admission ready** means the runtime has finished initialisation, passed its readiness checks, and is accepting tasks.
- A release is not validated by connectivity alone. Record both states independently, with the time each was observed, and confirm that "admission ready" was reached before any task is accepted.
- If the runtime reports connected but not admission ready, hold new work and investigate readiness rather than sending tasks to a partially initialised process.

## 2. Recovery preserves task identity and avoids duplicate execution

After a restart, crash, or reconnect, the runtime must resume the original work, not create a parallel copy of it.

- Reuse the original task identity when reconnecting or recovering; do not mint a new identity for an interrupted task.
- Reconcile the last known task state before resuming, including any external operations that may already have been executed.
- Check idempotency keys and recorded operation receipts before repeating a step. A retry must be a continuation of the original execution, not a second independent execution of the same task.
- When the outcome of a previous attempt is unknown, query the authoritative external state instead of blindly repeating the action.
- Confirm in the evidence that exactly one execution owns the task after recovery.

## 3. Confirm resource ownership, then accept new work only when ready

A runtime must not attach new tasks to resources that are still owned by a previous task.

- Before accepting a new task, identify which task owns the session, working copy, and any shared external resources.
- Confirm that the previous task has released ownership or has been explicitly handed off; ambiguous ownership is a stop condition.
- Accept a new task only after readiness is confirmed and ownership is unambiguous.
- Start a new task with a clean, attributable state: the new task must be able to point at its own inputs, outputs, and delivery artefacts.

## 4. Use a real new task, independent delivery, and a pull request or commit as acceptance evidence

Chat messages, status text, or an operator's assertion are not acceptance evidence. The evidence must come from an actual, independently executed task.

- Execute a genuinely new task rather than replaying a cached or simulated one.
- Require an independent delivery step with artefacts that can be opened and reviewed separately from the execution transcript.
- Require a real pull request or commit in the target repository. Read it back from the source-control service to confirm the repository, base branch, head branch, exact commit identifier, status, and changed files.
- Compare the read-back commit identifier with the delivered commit identifier; they must match exactly.
- Do not accept a draft pull request file, a proposed command that was never executed, or a link that cannot be resolved as evidence.

## Acceptance checklist

| Check | Evidence to collect | Pass condition |
| --- | --- | --- |
| Manager connected | Observed state and timestamp | Connection confirmed independently of readiness |
| Admission ready | Observed state and timestamp | Readiness confirmed before a task is accepted |
| Recovery identity | Task identity before and after recovery | Same task identity is resumed |
| No duplicate execution | Reconciliation record and operation receipts | Exactly one execution owns the task |
| Resource ownership | Ownership record for session and shared resources | Ownership is explicit and released before the next task |
| New task accepted only when ready | Assignment record | Readiness and ownership confirmed first |
| Real new task | Task record with independent inputs and outputs | Task was genuinely executed |
| Independent delivery | Artefacts addressable outside the transcript | Artefacts can be reviewed independently |
| Pull request or commit read-back | Repository, base, head, commit identifier, status, changed files | All fields match the delivered commit |

## Out of scope

- Browser automation and business end-to-end scenarios.
- Creation or mutation of cloud business resources.
- Claims about capabilities that are not part of the validated release.

## Recording results

For each check, record the command or observation used, the observed value, the result, and the time of observation. Partial results must be reported as partial; unexecuted checks must be marked as not run rather than assumed to pass.