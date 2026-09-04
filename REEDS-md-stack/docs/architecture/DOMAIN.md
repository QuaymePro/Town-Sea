# REEDS — Domain Architecture

## Domain modules

The initial modular monolith should organize code around business capabilities rather than technical layers alone.

Suggested modules:

- Identity & Access
- Tenancy / Agency
- Properties
- Media
- Search / Discovery
- Leads
- Viewing / Scheduling
- Calendar Integration
- Content / CMS
- AI Content Assistance
- Notifications
- Audit / Compliance
- Operations / Administration

The exact package names may evolve, but business boundaries should remain explicit.

## Core rule

A module owns its business rules and exposes deliberate application-level interfaces.

Avoid cross-module access to another module's persistence implementation.

## Property lifecycle

The PRD requires manual property management in Phase 1 while keeping the model compatible with future automated MLS/CRM ingestion.

Do not couple the domain model directly to one future feed format.

## Lead lifecycle

Guest leads may exist independently of authenticated client accounts.

Lead routing and assignment are business workflows and should not be implemented as ad-hoc UI logic.

## Scheduling

Scheduling must support:

- agent availability
- viewing requests
- approval/rejection
- automatic calendar sync mode
- manual `.ics` export mode
- inspection/test mode under strict production gating

Calendar-provider details belong behind integration adapters.

## Content

AI output is never automatically authoritative content.

AI draft/translation -> review -> explicit Apply/Publish.

## Financial boundary

The current PRD explicitly keeps financial transactions, contract negotiation, and physical viewings offline. Do not introduce an on-platform transaction workflow without a new product decision.
