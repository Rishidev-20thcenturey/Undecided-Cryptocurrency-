# Project Charter

- **Working title:** ORBIT
- **Status:** Stage 1 user validation pending; owner is initial maintainer; GitHub settings pending; independent review required before Stage 3 architecture approval
- **Protocol / coin / ticker:** not selected
- **License:** Apache-2.0 (selected; see `LICENSE`)

## Purpose

ORBIT's intended purpose is transparent, low-cost digital payments and reward distribution for independent online creators and contributors, on an open-source, independently operated network. The long-term final goal is an active social currency used for real transactions on that network, in the broad category of public native cryptocurrencies such as Bitcoin and Ether. This comparison describes an aspiration and destination only; it does not claim equivalent technology, adoption, value, or safety. This is a product hypothesis to validate with users, not a claim that the need or market fit is already proven. A testnet and external review are mandatory safety stages on the way to that final step; they are not the project's end goal. The motivation includes a hope for more cooperation and peace. That is an aspiration, not a claim that a coin can create peace or solve political problems.

**Privacy and auditability requirement:** keep individual payment details private while allowing anyone to verify that the blockchain's accounting is correct. This is a product requirement, not a proven capability; the exact privacy boundary and verification properties still need to be specified and independently reviewed. Public ledgers can leak metadata even when payment values are hidden. Fee targets, payout flows, privacy limits, and cryptocurrency price volatility remain open design questions. See [Privacy and public auditability](PRIVACY_AND_AUDITABILITY.md).

## Principles

1. **Safety before launch.** Early work has no monetary value. Start with simulations and a testnet; mainnet is a separate decision, not an automatic next step.
2. **Independent operation.** Protocol rules and node software must be usable by operators who are not the project owner. A live network must not depend on one GitHub account, organization, or Actions workflow.
3. **Transparent changes.** Record proposals and technical decisions in GitHub issues and pull requests. Important protocol changes need a written rationale and tests.
4. **No hidden custody.** Wallet keys stay under their owner's control and never belong in source control or CI. The project will not ask contributors to send funds or secrets.
5. **Honest communication.** Do not promise returns, price appreciation, guaranteed security, or guaranteed peace. Clearly label prototype and testnet software.
6. **Small, reviewable steps.** Prefer a simple, documented protocol and independent review over rushing to market.

## GitHub's role and its limits

GitHub is for collaboration: specifications, code, review, issue tracking, automated tests, and release artifacts. It is not a decentralized hosting platform for consensus, permanent block storage, or key custody. Actions may run tests and produce reproducible builds; they must not be treated as continuously running blockchain nodes.

For a real independently operated network, independent operators will need to run nodes on infrastructure they control. Until that exists, the project is a prototype—not a live independent cryptocurrency.

## Decisions still open

These choices must be discussed and documented before any mainnet design is treated as settled:

- Validate the creator/contributor use case with real users; define whether v1 is basic transfers, group reward distributions, or both.
- Define measurable low-fee targets and a sustainable fee model.
- Decide what payment/reward data is public, what privacy is expected, and whether users need optional privacy features.
- Consensus and threat model (including who can produce blocks and how the network handles attacks).
- Monetary policy: issuance, fees, initial distribution, and whether a supply cap exists.
- Protocol and implementation language.
- Governance and upgrade process, including how releases are verified.
- Confirm the final project name and ticker; ORBIT remains a working title.
- What “independent operation” requires in practice and who will run testnet nodes.

Do not imply these decisions have already been made. In particular, no supply, ticker, token, or launch date is promised.

## Money and launch boundary

No real-money token, sale, fundraising, or mainnet launch is permitted before the relevant roadmap gates are passed. Do not spend on listings, ads, or token-launch services during early development. A mainnet launch requires explicit review of security, operations, and applicable legal obligations, plus a documented go/no-go decision by the project owner and independent reviewers.
