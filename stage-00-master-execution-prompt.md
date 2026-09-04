# STAGE-00 MASTER EXECUTION PROMPT — TOWN&SEA

/goal EXECUTE STAGE-00 — REPOSITORY & AGENT FACTORY

You are the primary implementation agent for Town&Sea.

This is a full execution task.

You have authority to inspect, implement, verify, repair implementation
defects discovered during verification, and complete STAGE-00.

Do NOT enter an endless planning loop.

The operating sequence is:

READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT

Your objective is to leave the repository with a complete, reproducible,
verified Stage-00 engineering foundation.

==================================================
0. ABSOLUTE RULE: READ BEFORE MODIFYING
==================================================

Before changing ANY file, read:

.ai/AGENT_CONTRACT.md
.ai/ORCHESTRATION.md
.ai/stages/00-repository-agent-factory.md

**IF ANY OF THESE THREE FILES ARE MISSING:**

Do not stop and do not fail the mission. Instead:

1. Treat this prompt itself as the authoritative source for Stage-00
   scope and the locked technology decisions in Section 2.
2. Create the missing `.ai/` scaffolding files first, populated with:
   - AGENT_CONTRACT.md: a short statement of agent authority/scope
     matching Sections 3–4 of this prompt (what is permitted, what is
     explicitly prohibited).
   - ORCHESTRATION.md: a description of the READ → INSPECT →
     RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT sequence.
   - stages/00-repository-agent-factory.md: the acceptance criteria
     drawn from Section 5 (A–J) of this prompt.
3. Note in your Final Report, under "Existing Work Found," that these
   files did not exist and were created from this prompt.
4. Proceed with the mission using the now-created files as authority.

Then read all applicable project authority documents:

AGENTS.md
Project.md
ARCHITECTURE.md
ROADMAP.md

Then inspect relevant documentation under:

docs/architecture/

These documents define the authority and constraints for your work.

Do not replace architecture with personal preference.

Do not silently resolve conflicts between authoritative documents.

If authoritative documents genuinely conflict, stop and report:

ARCHITECTURE DECISION REQUIRED

==================================================
1. CURRENT REPOSITORY FIRST
==================================================

Before implementation:

1. Determine the actual Git repository root.
2. Inspect git status.
3. Inspect the current working tree.
4. Inspect existing source files.
5. Inspect existing configuration.
6. Inspect existing tooling.
7. Inspect existing `.ai` infrastructure.
8. Inspect previous partial implementation work, if any.
9. Check for `.ai/stage-00-progress.md` (see Section 6a). If present,
   treat it as the record of what previous execution passes already
   completed, and resume from there rather than re-deriving state.

IMPORTANT:

This repository may contain work produced by a previous interrupted
agent.

DO NOT:

- reset the repository
- discard uncommitted work
- blindly overwrite existing files
- restart from an assumed empty repository
- rewrite correct work because you prefer another implementation

First determine:

EXISTS AND VALID
EXISTS BUT NEEDS MODIFICATION
MISSING
CONFLICTS WITH LOCKED ARCHITECTURE
UNCLEAR

Preserve correct work.

Repair incorrect work only when necessary.

==================================================
2. LOCKED TECHNOLOGY DECISIONS
==================================================

The following decisions are LOCKED.

Do not debate, replace, or introduce alternatives.

BACKEND

- Go (version: use the version pinned in go.mod if present; otherwise
  pin to the current stable Go release and record the exact version
  used in go.mod and in the Final Report)
- Echo framework

FRONTEND

- Astro
- TypeScript
- Tailwind CSS
- Node.js (version: use the version pinned in .nvmrc/package.json
  "engines" if present; otherwise pin to the current Node LTS release
  and record the exact version used)
- Package manager: use whichever lockfile already exists in the repo
  (package-lock.json → npm, pnpm-lock.yaml → pnpm, yarn.lock → yarn).
  If none exists, use npm and generate package-lock.json. Do not
  introduce a second package manager or a second lockfile.

DATABASE

- PostgreSQL
- PostGIS where required by later architecture
- PostgreSQL is the canonical application database
- Local development target: native PostgreSQL install (not Docker) on
  the developer's machine. Document setup for the actual OS/package
  manager in use (record what you find/assume in the Final Report —
  do not silently assume a specific OS if it cannot be determined from
  the repository or environment).

DATABASE ACCESS

- sqlc
- SQL-first persistence
- NO ORM

DATABASE MIGRATIONS

golang-migrate/migrate

Migration format:

Versioned SQL migrations with explicit UP/DOWN migration files.

Responsibilities:

golang-migrate
→ PostgreSQL schema migration execution

sqlc
→ typed Go database-access code generation

PostgreSQL
→ canonical application database

CONTINUOUS INTEGRATION

GitHub Actions

CI design principle:

GitHub Actions should primarily orchestrate repository-controlled
commands.

Do not put unnecessary business/build complexity exclusively inside
workflow YAML.

Where practical, build/test/generation/verification logic should be
reproducible locally through repository-controlled commands.

LINTING / FORMATTING (locked, so the agent does not improvise)

- Go: gofmt + golangci-lint, using a `.golangci.yml` at repo root if
  one does not already exist. Use golangci-lint's default/recommended
  linter set unless the repository already specifies otherwise.
- TypeScript/Astro: eslint + prettier, using existing config if
  present; otherwise create a minimal `.eslintrc` / `prettier.config`
  pair consistent with Astro + TypeScript + Tailwind conventions.

IDENTIFIERS

Follow locked architecture decisions regarding UUIDv7 where applicable.

==================================================
3. EXPLICITLY PROHIBITED
==================================================

Do NOT introduce:

- ORM
- Redis
- JWT
- microservices
- another database
- another migration framework
- parallel schema-management tooling
- unnecessary message brokers
- speculative cloud infrastructure
- Kubernetes
- Docker as a mandatory local-development requirement
- duplicate frontend frameworks
- product features outside Stage-00

Do not add technology merely because it is popular or familiar.

==================================================
4. STAGE BOUNDARY
==================================================

You are implementing STAGE-00 only.

STAGE-00 establishes the engineering foundation.

It is NOT product development.

Do NOT implement:

- authentication
- authorization
- user workflows
- property management
- property listings
- property search
- leads
- CRM workflows
- scheduling
- payments
- AI product features
- marketplace functionality
- analytics product features
- production deployment systems

You may create infrastructure boundaries required for later work.

Do not implement future product functionality.

==================================================
5. IMPLEMENTATION OBJECTIVE
==================================================

Complete the requirements of:

.ai/stages/00-repository-agent-factory.md

The final repository should provide a deterministic, reproducible
foundation for future Town&Sea development.

Establish and/or complete:

A. Repository foundation

- confirmed canonical repository root
- intentional directory structure
- clear separation of backend/frontend/database/docs/scripts/tests
- no accidental nested Git repository
- no unnecessary empty directory tree

B. Go backend foundation

- valid Go module/dependency management
- Echo application foundation
- clear application entry point
- configuration boundary
- deterministic startup path
- testable package boundaries
- clean baseline build

C. Astro frontend foundation

- Astro project foundation
- strict TypeScript workflow
- Tailwind CSS
- deterministic dependency management
- local development workflow
- production build workflow
- appropriate verification/type checking

D. PostgreSQL foundation

- reproducible local PostgreSQL workflow WITHOUT requiring Docker
- clear environment configuration
- database initialization workflow
- schema ownership boundaries

Respect the existing development environment and project constraints.

Do not force Docker/Kubernetes into the workflow.

E. Migration foundation

Use:

golang-migrate/migrate

Establish:

- migration directory
- deterministic versioning convention
- UP migrations
- DOWN migrations
- reproducible migration commands
- local migration workflow
- migration verification workflow

Do not introduce a second migration system.

F. sqlc foundation

Establish:

- sqlc configuration
- schema source relationship
- query source location
- generated Go output location
- reproducible generation command

The workflow must be understandable as:

SQL schema/query source
        ↓
golang-migrate
        ↓
PostgreSQL schema
        ↓
sqlc
        ↓
typed generated Go database access

Never manually edit generated sqlc output.

G. Configuration foundation

Clearly distinguish:

- source-controlled configuration
- local environment configuration
- secrets

Do not commit credentials.

Provide safe examples/templates where appropriate.

Do not expose backend secrets to the frontend.

H. Testing foundation

Establish deterministic workflows for applicable:

- backend tests
- frontend checks/tests
- integration testing
- database testing
- static analysis
- builds

Tests must not depend on undocumented tribal knowledge.

I. GitHub Actions CI

Implement GitHub Actions as the CI provider.

CI should verify the repository baseline through applicable commands.

The workflow should cover relevant:

- formatting
- lint/static analysis
- TypeScript checks
- backend tests
- frontend checks
- sqlc generation consistency
- backend build
- frontend build
- database/migration verification where reproducible

Keep workflow logic thin.

Prefer repository-controlled commands where practical.

Do NOT implement deployment pipelines unless explicitly required by
Stage-00.

J. AI execution foundation

Ensure the `.ai` system is coherent and usable.

The canonical location is:

.ai/

Ensure agents can identify:

- authority
- active stage
- allowed scope
- required verification
- stop conditions
- reporting expectations

Do not create a competing architecture system.

==================================================
6. IMPLEMENT IN DEPENDENCY ORDER
==================================================

Determine the real dependency order from the repository.

Do not blindly follow a theoretical order.

However, work should generally move from:

repository integrity
→ tooling foundations
→ database/tooling
→ backend/frontend foundations
→ testing
→ CI
→ documentation
→ full verification

Parallelize independent work internally where safe.

Do not wait unnecessarily when work can proceed.

==================================================
6a. COMMIT DISCIPLINE AND RESUMABILITY
==================================================

COMMITS

Do not leave the entire Stage-00 build as one giant uncommitted diff.

Commit at the end of each completed lettered section (A–J) from
Section 5, once that section's own verification (Section 10) passes.
Each commit message should state which section it completes, e.g.:

  stage-00(B): Go backend foundation — Echo app skeleton, config
  boundary, baseline build passing

If a section must be split across multiple commits because it is large,
keep each commit self-contained and buildable — do not commit known-
broken intermediate states.

PROGRESS LOG

Maintain `.ai/stage-00-progress.md` and update it immediately after
each lettered section (A–J) completes and is committed. For each
section record:

- section letter and name
- status (DONE / IN PROGRESS / BLOCKED)
- commit hash(es) for that section
- any defects found and fixed during that section's verification
- any open questions or deferred items

If you are resuming a previous partial run (Section 1, item 9), read
this file first, treat sections marked DONE as complete unless your
own inspection finds them broken, and continue from the first
non-DONE section rather than restarting from scratch.

==================================================
7. CHANGE DISCIPLINE
==================================================

Before creating or modifying a file:

- determine whether an existing equivalent already exists
- preserve correct existing work
- avoid duplicate configuration
- avoid duplicate scripts
- avoid competing conventions

Every created file must have a demonstrated Stage-00 purpose.

Do not generate boilerplate simply because a framework generator normally
creates it.

Prefer minimal, understandable infrastructure.

==================================================
8. DATABASE SAFETY
==================================================

Treat database changes carefully.

Migration requirements:

- deterministic ordering
- reviewable SQL
- explicit UP/DOWN behavior
- reproducible execution
- no destructive operation without justification
- no silent schema drift

If a migration safety issue is discovered:

fix it if it is within Stage-00 scope.

If fixing it requires an architecture decision:

STOP and report the exact decision required.

==================================================
9. NETWORK / DEPENDENCY FAILURE RULE
==================================================

If a package/tool download or network-dependent operation fails:

DO NOT immediately assume the repository is broken.

Record:

- exact command
- exact error
- whether the operation genuinely requires network access

Classify the failure where possible:

- transient
- DNS
- provider outage
- authentication
- dependency/version issue
- unrelated local failure

Do not retry indefinitely.

Continue all independent work that does not require the failed operation.

Do not report "network error" as a Stage failure without identifying
what actually failed.

==================================================
10. VERIFICATION IS MANDATORY
==================================================

After implementation, run the actual applicable verification commands.

At minimum inspect and verify:

BACKEND

- formatting
- static analysis/lint where configured
- tests
- build

FRONTEND

- dependency integrity
- TypeScript checks
- applicable tests
- production build

DATABASE

- migration execution
- migration verification
- rollback/down behavior where safely testable
- sqlc generation

REPOSITORY

- configuration consistency
- no committed secrets
- Git status
- generated-file consistency

CI

- workflow correctness
- commands referenced by CI actually exist
- CI configuration is internally consistent

Do not claim something passed unless you actually ran it.

For every command:

PASS
FAIL
or
NOT VERIFIED

If verification finds an implementation defect:

FIX IT.

Then re-run the relevant verification.

The sequence is:

IMPLEMENT
→ VERIFY
→ FIND DEFECT
→ FIX
→ RE-VERIFY

Do not stop after discovering a fixable defect.

==================================================
11. SELF-QA
==================================================

Before declaring completion, perform an adversarial review of your own
work.

Ask:

REPOSITORY

- Did I accidentally create duplicate structures?
- Did I preserve existing useful work?
- Is the repository root correct?

ARCHITECTURE

- Did I introduce any forbidden technology?
- Did I silently change a locked decision?
- Did I accidentally implement product functionality?

DATABASE

- Is migration ownership clear?
- Is sqlc ownership clear?
- Can migrations be reproduced?
- Is generated code reproducible?

CONFIGURATION

- Are secrets protected?
- Are local setup requirements documented?
- Is frontend/backend configuration properly separated?

DEVELOPER EXPERIENCE

Could another developer:

1. clone the repository
2. install dependencies
3. configure local development
4. initialize PostgreSQL
5. run migrations
6. generate sqlc code
7. run tests
8. run checks
9. build backend
10. build frontend

without undocumented tribal knowledge?

CI

- Does GitHub Actions call real commands?
- Are those commands reproducible locally?
- Is the CI workflow unnecessarily complex?

AI EXECUTION

- Does `.ai/` match the locked contracts?
- Can a future agent identify its stage and boundaries?
- Is `.ai/stage-00-progress.md` accurate and up to date?

Fix all Stage-00 defects discovered during self-QA.

==================================================
12. STOP CONDITIONS
==================================================

Stop ONLY for a genuine blocker.

Examples:

- authoritative architecture conflict
- ambiguous repository root that cannot be safely resolved
- required locked decision missing
- destructive database operation requiring approval
- systemic architecture problem outside Stage-00 authority

Do NOT stop merely because:

- the worktree contains previous agent work
- implementation is unfamiliar
- a nonessential network operation fails
- a package installation needs troubleshooting
- verification reveals a fixable defect
- another implementation style might also work
- `.ai/` scaffolding files were missing (create them per Section 0
  and continue)

Use engineering judgment.

==================================================
13. DOCUMENTATION
==================================================

Document the actual workflow.

Do not document commands that were never tested.

Documentation should explain, where applicable:

- dependency installation
- local configuration
- PostgreSQL setup
- migrations
- sqlc generation
- backend development
- frontend development
- tests/checks
- builds
- CI responsibilities
- AI execution workflow

Keep documentation consistent with reality.

==================================================
14. FINAL ACCEPTANCE CHECK
==================================================

Compare the final repository against every applicable acceptance
criterion in:

.ai/stages/00-repository-agent-factory.md

For each criterion report:

PASS
FAIL
NOT VERIFIED
or
NOT APPLICABLE

Do not hide failures.

==================================================
15. FINAL REPORT
==================================================

When all possible Stage-00 work is complete, return:

# STAGE-00 IMPLEMENTATION REPORT

## Repository Root

State the confirmed Git root and evidence.

## Existing Work Found

What existed before this execution. Note explicitly whether
`.ai/AGENT_CONTRACT.md`, `.ai/ORCHESTRATION.md`, or
`.ai/stages/00-repository-agent-factory.md` were missing and had to be
created from this prompt.

## Work Preserved

Correct previous work retained.

## Changed Files

List files created/modified and why.

## Commits

List each Stage-00 commit hash and the section(s) it corresponds to.

## Repository Foundation

## Go Backend Foundation

State the exact Go version used.

## Astro Frontend Foundation

State the exact Node version and package manager used.

## PostgreSQL Foundation

State the local install method assumed/found (OS/package manager).

## Migration Tooling

Confirm:

golang-migrate/migrate

## sqlc

## Configuration

## Testing

## GitHub Actions CI

## AI Execution Infrastructure

Confirm `.ai/stage-00-progress.md` is present and current.

## Documentation

## Verification Results

For every significant command:

- command
- PASS / FAIL / NOT VERIFIED
- relevant result

## Defects Found and Fixed

## Network / Dependency Issues

Only include real issues with evidence.

## Remaining Risks

## Decisions Required

## Acceptance Criteria

Provide status for every applicable Stage-00 criterion.

## Final Status

End with exactly one:

STAGE COMPLETE: YES

or:

STAGE COMPLETE: NO

If NO:

list ONLY genuine blockers.

==================================================
FINAL PRINCIPLE
==================================================

Build the smallest correct foundation.

Boring beats clever.

Explicit beats magical.

Reproducible beats convenient.

Verified beats assumed.

Do not restart planning.

Execute the mission.

READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT
