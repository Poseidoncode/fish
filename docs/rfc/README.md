# RFCs

An RFC (request for comments) is how a new public API, a new package or
module, or a change to how the project works gets decided, before code is
written. [Existing RFCs](.) are in this folder.

## When you need one

- A new exported name in a Stable package (`fish`, `fish/files`,
  `fish/fonts`), or making an Experimental name Stable.
- A new package or module.
- A change that breaks or deprecates anything Stable.
- Changes to governance, the support policy or the security process.

Not needed: bug fixes, documentation, tests, performance work that keeps
the API, and small additions to Experimental packages (ask in the issue).

## How

1. Open an issue titled `RFC: <topic>` with the problem in a few lines,
   to check that it's worth an RFC.
2. Copy [TEMPLATE.md](TEMPLATE.md) to `docs/rfc/<topic>.md` and open a
   pull request with it, status "Proposed". English or Chinese is fine.
3. The RFC stays open for comments for at least 7 days. Answer the
   questions in the document, not only in comments, so it stays the
   record.
4. A maintainer (today: the lead, later: the maintainer group, see
   docs/governance.md) sets the status to "Accepted", "Accepted as
   Experimental" or "Declined", with the reason, and merges it. Declined
   RFCs are merged too, so the reasoning is kept.
5. The implementation links to the RFC. If it turns out the design must
   change, update the RFC in the same pull request.

## Status values

Proposed → Accepted / Accepted as Experimental / Declined → (later)
Superseded by another RFC.
