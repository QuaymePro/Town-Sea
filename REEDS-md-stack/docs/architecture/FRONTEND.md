# REEDS — Frontend Architecture

## Stack

- Astro
- TypeScript
- Tailwind CSS

## Application shape

Treat the frontend as one coherent application.

Reusable components should live in a consistent design/component system.

## Styling

Tailwind is the primary styling system.

Avoid one-off hardcoded styling when a reusable token/component pattern is appropriate.

## Component sources

External component/design systems may be adapted where useful, but imported components must be normalized into REEDS conventions rather than creating a disconnected visual subsystem.

## Responsive behavior

Desktop can use premium parallax/scroll-triggered effects.

Mobile must automatically degrade heavy effects to protect:

- load performance
- battery
- accessibility
- SEO

The `force_mobile_ux` review override may be used to inspect this behavior on desktop.

## Images

Use optimized responsive images, appropriate modern formats, lazy loading, and stable dimensions to avoid layout shift.

## Accessibility

Target WCAG 2.1 AA.

Do not prevent pinch-to-zoom.

All meaningful images need meaningful alt text.

## Localization

EN/FR/IT are product requirements.

Do not mix languages accidentally in UI/navigation.

Currency display is separate from locale selection.

## Data

The frontend consumes API/application contracts. It must not access PostgreSQL directly.

## Performance

Protect the TTFB and overall performance requirements from the PRD. Measure rather than guessing.
