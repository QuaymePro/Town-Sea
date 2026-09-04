# Agent Contract — REEDS (Town&Sea)

**Project:** REEDS (Town&Sea) — luxury real-estate discovery platform.

**Scope of authority:** Stage-00 (Repository & Agent Factory) engineering foundation only.
Agents operating under this contract must not implement application features, business logic, or higher-stage infrastructure beyond what Stage-00 explicitly authorises.

---

## Locked Technology Decisions

These are resolved. Do not revisit, debate, or "improve" them.

| Layer | Choice |
|---|---|
| Backend runtime | Go (latest stable) |
| Backend framework | Echo |
| Frontend framework | Astro |
| Frontend language | TypeScript (strict mode) |
| Frontend styling | Tailwind CSS |
| Database | PostgreSQL |
| Query layer | sqlc (generated Go, no ORM) |
| Migrations | golang-migrate |
| CI | GitHub Actions |

## Explicitly Prohibited

The following are **not** to be introduced at any stage without explicit written approval that reverses this restriction:

- ORM libraries
- Redis or any caching layer
- JWT or token-based auth schemes (auth is out of scope for Stage-00)
- Microservices architecture
- Docker as a mandatory build/run dependency
- Kubernetes or any orchestration platform
- Message brokers or async queues
- Speculative cloud infrastructure (AWS, GCP, Azure provisions, Terraform, Pulumi)

If a task appears to require any of these, stop and flag it as a genuine blocker.

---

## Agent Operating Rules

### 1. Read Authority Docs First
Before modifying any file, read the relevant authority documents:
- `.ai/AGENT_CONTRACT.md` (this file)
- `.ai/ORCHESTRATION.md`
- `.ai/stages/00-repository-agent-factory.md`

Know what Stage-00 authorises before touching code.

### 2. Preserve Existing Correct Work
If you encounter code or configuration that correctly implements a Stage-00 requirement, do not rewrite it for stylistic preference. Verify it meets acceptance criteria and move on.

### 3. Verify After Implementing
Every implementation task must be followed by verification:
- Run the relevant build, test, or lint command.
- Confirm the output indicates success.
- If verification fails, fix before proceeding.

### 4. Stop for Genuine Blockers Only
Do not stop because a task is unfamiliar or requires research. Stop only when:
- An authority doc is missing or contradictory.
- A locked technology decision is being challenged.
- A system dependency is genuinely unavailable.
- The correct action is ambiguous and no disambiguation path exists.

### 5. Report
When work is complete (or stopped), report clearly:
- What was done.
- What was verified.
- What, if anything, remains.

---

## Authority Hierarchy

1. `.ai/AGENT_CONTRACT.md` — constraints and prohibitions.
2. `.ai/ORCHESTRATION.md` — execution methodology.
3. `.ai/stages/00-repository-agent-factory.md` — acceptance criteria for current stage.

If any document contradicts another, this hierarchy determines which prevails. Flag the contradiction rather than guessing.
