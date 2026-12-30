# Governance

How decisions are made in Fish, and how that changes as the project
grows. [中文版](governance.zh-TW.md)

## Today: one lead maintainer

Fish is led by its author, who makes final decisions. To keep that
accountable:

- Every significant decision is written down as an ADR in
  [docs/adr](adr), with the options and the reason for the choice.
- New public API goes through an RFC ([docs/rfc/README.md](rfc/README.md))
  that anyone can comment on, open for at least 7 days.
- Releases follow [RELEASING.zh-TW.md](../RELEASING.zh-TW.md) and the
  [support policy](support-policy.md); security issues follow
  [SECURITY.md](../SECURITY.md).

## Stages

| Stage | When | How decisions are made |
| --- | --- | --- |
| Lead maintainer | Now | The lead decides; ADRs and RFCs record why. |
| Maintainer group | Three regular contributors | Contributors with a record of reviewed changes are invited as maintainers with commit access, listed in MAINTAINERS.md and CODEOWNERS. Pull requests need two approvals. Disputes and new modules are decided by a majority of maintainers; the lead breaks ties. |
| Fiscal host | Regular sponsorship income | The project joins a fiscal host (such as Open Source Collective) so money is held and spent in the open. Spending is decided by the maintainers and published monthly with what the money paid for. |

A regular contributor has had at least five non-trivial pull requests
merged over three months, and reviews others' work.

## Becoming a maintainer

Any maintainer may propose someone; the others have 7 days to object.
Maintainers who are inactive for six months move to emeritus and may
come back by asking.

## Money

Sponsorship (GitHub Sponsors, OpenCollective), grants and paid support
are possible sources; see the long-term plan. Whatever comes in is
reported publicly, and part goes to upstream Gio, on whose work Fish
stands. No sponsor buys a say over the roadmap or the code review.

## Changing this document

By an RFC, like any other significant decision.
