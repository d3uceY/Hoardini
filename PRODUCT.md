# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Small inventory teams — a stockroom lead, a shop owner, or a warehouse clerk working a
desktop screen at a bench or counter, often with a second tab open to orders. *(inferred:
the repository names auth and users modules and a stock-management purpose, but no
personas or role model have been confirmed by the user.)*

## Product Purpose

Hoardini is a stock management system: what is on hand, what moved, what is running out,
and who ordered it. Success is a person answering "how much is left, and what needs
attention today" in one screen without opening a spreadsheet.

## Positioning

Not yet established. The repository records the mechanism (modular monolith with an
independent Go API) but no positioning claim. *(open decision)*

## Operating Context

- Desktop-first, operated in daylight in a stockroom, back office, or shop counter.
- Sessions are short and repetitive: check totals, scan a list, mark a status.
- The API is served from `/api/v1`; the frontend is a Vite + React + TypeScript app with
  Tailwind CSS v4.

## Capabilities and Constraints

- Confirmed in the repository: accounts and sessions (auth + users modules), a JWT access
  token with rotating refresh tokens, an OpenAPI description at `backend/docs/openapi.yaml`.
- Confirmed in the repository: the frontend is still a shell (`App.tsx` renders a heading
  and one line of copy). No design system, tokens, or components exist yet.
- Not yet modelled: products, stock levels, orders, suppliers, locations, movements.
  Inventory concepts in any design must be treated as illustrative until the API defines
  them.

## Brand Commitments

- Name: Hoardini.
- Mark: `assets/hoardini-mark.svg` — a plum (`#573A7A`) rounded square with a white mark.
  The plum is the only established brand colour and is binding.
- No voice, typography, or photography commitments exist yet.

## Evidence on Hand

- `backend/docs/openapi.yaml`, `backend/db/migrations/00001_init.sql`, and the Go modules
  are the only real capability evidence.
- No customers, testimonials, benchmarks, or product photography exist. Do not fabricate
  them in any surface.

## Product Principles

1. The number first. A screen earns its place by making one quantity legible at a glance.
2. Repetition over delight. The same person does the same thing forty times a day.
3. Never hide a state. Undelivered, low, cancelled, and sold out are the content, not an
   afterthought.
4. Density is a service. Operators read tables; leave room for rows, not for decoration.

## Accessibility & Inclusion

No product-specific standard has been confirmed. The design system holds itself to WCAG 2.2
AA for text and interactive targets, and to keyboard-only operation of every control.
