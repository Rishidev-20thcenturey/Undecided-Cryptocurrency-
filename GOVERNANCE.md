# ORBIT project governance

**Status:** owner-approved interim rules (2026-12-18); independent reviewer roster and GitHub settings are pending.  
**Scope:** collaboration and releases for this repository only. These rules are not on-chain governance.

## Current project state

ORBIT is an experimental local-development project, not a public network. The repository contains a Python JSON-ledger demo and a separate Cosmos SDK/CometBFT application scaffold with a disposable same-machine three-validator smoke test. The Python ledger's faucet is unauthenticated, and an operator who can edit its JSON file can rewrite history and recompute hashes; its signatures and local writer lock do not provide distributed consensus. The Go smoke test does not establish independently operated validators or production recovery. The V0.1 testnet specification is still an unapproved decision draft; there is no mainnet, public or independently operated testnet, or real-value asset. PR #11 was merged after CI passed without an independent human review; that merge is not security or protocol approval. The project owner has confirmed ownership and approved these interim rules, and will serve as the initial repository maintainer; their account handle is not recorded here. No independent technical/security reviewer has been appointed. GitHub automation or AI-generated work may assist, but human maintainers remain responsible for accepting changes and authorizing releases.

## Roles

- **Repository owner / initial maintainer:** the project owner controls GitHub settings and handles day-to-day repository stewardship unless additional maintainers are appointed.
- **Additional maintainers:** review and merge changes after they are formally appointed and listed in this file.
- **Independent reviewers:** review protocol, consensus, monetary-policy, and cryptographic/privacy changes. A reviewer should disclose relevant conflicts of interest.
- **Contributors:** propose changes through issues and pull requests; submitting a proposal does not grant merge or release authority.

No one should claim that a community vote, token-holder vote, or on-chain governance system exists until one is actually designed, reviewed, and adopted.

## Decision process

1. Use a GitHub issue to describe the problem, intended users, alternatives, and likely security, privacy, operational, and economic impacts.
2. Record accepted protocol-level decisions in `docs/decisions/` using the decision template. Keep the rationale and trade-offs visible, including dissenting technical concerns.
3. Make changes through a pull request. Protocol and cryptographic changes require tests plus review by someone other than the author; mainnet-critical changes also require qualified independent review before release.
4. Do not treat reactions, polls, or marketing engagement as technical approval.
5. If a decision needs to be reversed, create a new decision record that explains why and how users/operators are affected.

## Releases and conflicts of interest

There are no software releases yet. Before any future release, publish its source revision, build instructions, known limitations, and verification method. Release authority and GitHub permissions must be explicitly configured before release candidates exist.

Contributors and maintainers should disclose financial or organizational interests relevant to a proposal, including any proposed allocation or paid work. No hidden token allocations, guaranteed-return claims, or undisclosed launch arrangements are acceptable project practice.

## Decisions still required

- Confirm the final project name (ORBIT remains a working title); Apache-2.0 is selected.
- Recruit an independent technical/security reviewer before Stage 3 architecture approval; this is not required for routine repository work or early research.
- Exact pull-request review and release permissions configured in GitHub.
- Final conflict-of-interest and dispute-handling process.

These are interim repository rules, not a mature community constitution or on-chain governance system.
