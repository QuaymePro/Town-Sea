# Orchestration Protocol — Stage-00

This document defines how agents execute work within the REEDS (Town&Sea) project.

---

## Execution Sequence

Every piece of work follows this sequence without exception:

```
READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT
```

| Phase | Action |
|---|---|
| **READ** | Read authority docs (AGENT_CONTRACT, ORCHESTRATION, current stage file). Understand scope and constraints before touching anything. |
| **INSPECT** | Examine the current state of the repository. What exists? What is the structure? What has already been done? |
| **RECONCILE** | Compare current state against acceptance criteria. Identify what is done, what is missing, what is wrong. Formulate a plan. |
| **IMPLEMENT** | Make the minimum necessary changes to satisfy acceptance criteria. Work within locked constraints. |
| **VERIFY** | Run the relevant command to confirm the implementation works (build, test, lint, generate). |
| **SELF-QA** | Review your own work critically. Did you introduce regressions? Did you miss edge cases? Is the output correct? |
| **FIX** | If verification or self-QA revealed issues, fix them. Return to VERIFY. Do not report partial work as complete. |
| **REPORT** | Document what was done, what was verified, and what remains. Commit if the work is clean. |

---

## Commit Discipline

Commits are the unit of recoverable progress.

- **Commit after each section (A through J) passes verification.** Do not batch multiple sections into one commit.
- **Commit messages must reference the section letter and a brief description.** Examples:
  - `stage-00: A — repository foundation`
  - `stage-00: B — Go backend skeleton`
  - `stage-00: I — GitHub Actions CI pipeline`
- **Do not commit broken work.** If verification fails, fix before committing.
- **Do not commit generated artifacts that should be gitignored.** Verify `.gitignore` coverage before committing.

---

## Progress Tracking

Progress is tracked in `.ai/stage-00-progress.md`.

### Format

```
| Section | Status    | Verified | Commit | Notes |
|---------|-----------|----------|--------|-------|
| A       | complete  | ✓        | abc123 |       |
| B       | in-progress | —      |        |       |
| C       | pending   | —        | —      |       |
| ...     | ...       | ...      | ...    | ...   |
```

### Status Values

| Value | Meaning |
|---|---|
| `pending` | Not yet started. |
| `in-progress` | Being worked on. No commit yet. |
| `complete` | Implemented, verified, and committed. |

### Updating

- Update the progress file at the start of work (read current state) and at completion (mark done).
- The progress file is the source of truth for what has been accomplished.

---

## Resumability

Agents must be able to resume work from any interruption point.

1. **Before starting work**, read `.ai/stage-00-progress.md` to determine current state.
2. **Skip sections already marked `complete`** with a verified commit.
3. **Pick up `in-progress` sections** by re-running VERIFY from the last known state.
4. **Start from the first `pending` section** if no section is in-progress.

This means every commit must leave the repository in a valid state, and the progress file must accurately reflect reality.

---

## Network Failure Handling

Not all failures are the same. Classify before acting.

| Classification | Description | Action |
|---|---|---|
| **Transient** | DNS timeout, 5xx from a registry, rate limiting. | Retry up to 3 times with exponential backoff (5s, 15s, 45s). |
| **Persistent** | Repeated failures after retries, auth errors, 404 on expected resources. | Stop. Report the failure with full context. Do not retry indefinitely. |
| **Environmental** | No network access, proxy blocking, firewall. | Stop. Report as a genuine blocker. Suggest offline alternatives if any exist. |
| **Expected** | Resource intentionally unavailable (e.g., private repo not configured). | Stop. Report with instructions for the human to resolve. |

**Never retry a persistent failure more than 3 times.** Flag it and move on or stop.

---

## Database Safety

PostgreSQL work must be deterministic and reviewable.

1. **Deterministic ordering:** Migrations must be versioned and applied in strict numerical order. Never rely on filesystem sort order or timestamps alone.
2. **Reviewable SQL:** All SQL in migrations must be human-readable. Prefer explicit column names over `SELECT *`. No obfuscated or generated migration SQL.
3. **Explicit UP/DOWN:** Every migration must provide both an `UP` and a `DOWN` operation. A migration without a rollback path is incomplete.
4. **No destructive operations without confirmation:** Dropping tables, columns, or indexes requires explicit acknowledgement in the stage plan.
5. **Local-first:** All database operations must work against a local PostgreSQL instance. No cloud database dependencies for development or CI.

---

## Disambiguation

When the acceptance criteria are ambiguous:

1. Re-read the criteria literally. The literal reading is usually sufficient.
2. If still ambiguous, choose the simplest interpretation that satisfies the stated requirement.
3. Document the interpretation in the commit message or progress notes.
4. Flag the ambiguity in the report so a human can clarify for future stages.
