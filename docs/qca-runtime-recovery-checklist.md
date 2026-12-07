# Managed runtime recovery checklist

This checklist is a generic operational acceptance guide for recovering a managed runtime after
a management connection outage or a local program upgrade. It is written for operators and
reviewers who must decide whether the runtime is ready to accept new work. It does not describe
features of any specific product release; every item is an operational check to be verified in
the reader's own environment.

Verification reference: qca-readiness-20261207

## 1. Separate "manager connected" from "admission ready"

A successful management connection is only a transport-level signal. Treat the two states as
different gates:

- **Manager connected** — the management channel reports an active connection. This proves the
  channel is up; it does not prove that the runtime can accept work.
- **Admission ready** — the runtime has finished recovery, reported a consistent identity, and
  declared that it can accept a new task.

Do not infer admission readiness from a connected indicator alone. Record both states separately
and require an explicit admission-ready signal before dispatching new work.

## 2. Preserve the original task identity and avoid duplicate execution

When a runtime reconnects after an interruption, first establish what it was doing before:

- Keep the original task identity, that is, the same task reference that was used before the
  interruption.
- Determine whether the previous attempt is still running, already finished, or stopped.
- Resume or reattach to that work instead of starting a second copy of the same task.
- If the previous attempt has stopped, close it explicitly and record why before accepting a
  replacement.

Two executions of one task can produce conflicting resources or duplicate side effects. A new
task should be accepted only when the earlier one is known to be stopped or completed.

## 3. Confirm resource ownership and accept new work only when ready

- Inventory the resources associated with the recovered runtime and confirm which task owns each
  one. Do not reuse a resource whose ownership is unclear.
- Release or quarantine resources that belong to a task that will not be resumed.
- After ownership is confirmed and the runtime reports admission readiness, accept exactly one
  new task and record the handover.

## 4. Use real evidence for acceptance

Acceptance should be based on work actually performed, not on a connection status alone:

- A real new task was accepted after the recovery and completed end to end.
- Delivery produced independent artifacts that can be inspected separately from the runtime that
  produced them.
- A pull request or commit exists that records the change, with a readable repository, branch,
  head revision and changed files.
- The verification result, including any command outcomes, matches the delivered artifacts.

## General operational acceptance checklist

- [ ] Manager connection state and admission readiness are recorded as separate states.
- [ ] The original task identity is preserved after recovery.
- [ ] No duplicate execution of the previous task is observed.
- [ ] Resource ownership is confirmed and ambiguous resources are not reused.
- [ ] A new task is accepted only after an explicit admission-ready state.
- [ ] A real new task completes end to end.
- [ ] Independent delivery artifacts are produced and readable.
- [ ] A pull request or commit records the change with repository, branch, head revision and
      changed files.
- [ ] Recorded verification results match the delivered artifacts.

## Notes

- This checklist is generic. It is not a statement that a particular product already implements
  every item.
- Do not include credentials, private endpoints, internal identifiers or local paths in any
  record produced from this checklist.
