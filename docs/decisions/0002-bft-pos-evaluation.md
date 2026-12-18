# Decision 0002: Evaluate BFT proof of stake as the leading consensus candidate

- **Status:** Accepted for evaluation only; not a final consensus selection
- **Date:** 2026-12-18
- **Author:** Project owner
- **Reviewers:** Independent protocol/security review pending

## Context

ORBIT's intended use is low-cost digital payments and reward distribution for independent online creators and contributors. The network must be independently operated, and private payment details must coexist with publicly verifiable accounting. No user research or operator recruitment has yet validated the full set of requirements.

## Decision

Evaluate mature BFT-style proof-of-stake frameworks first as the leading candidate because their low-energy operation and deterministic finality may fit frequent, low-cost payouts. Do not write a new consensus algorithm. This decision authorizes investigation only; it does not select a framework or approve a mainnet architecture.

## Alternatives considered

- **Proof of work:** open participation, but hardware/energy costs, mining concentration, fee variability, and confirmation behavior need to be weighed against the low-cost goal.
- **Permissioned/federated consensus:** potentially simpler and cheaper to operate, but users must trust a fixed operator group, which weakens the independent-network goal.

## Consequences and follow-up

- Compare specific mature frameworks, maintenance health, license terms, upgrade model, resource requirements, and consensus safety assumptions.
- Design a credible path to multiple independently controlled validators; a small owner-controlled set is not sufficient for the stated goal.
- Analyze stake concentration, censorship, collusion, outages, slashing or equivalent recovery, and bootstrap distribution.
- Treat payment privacy as a separate cryptographic design; do not assume consensus provides it or implement custom cryptography.
- Keep supply, genesis, rewards, and any token value undecided until the architecture and economic-security design are reviewed.
- Obtain an independent reviewer before approving a protocol/privacy architecture or writing production code.
