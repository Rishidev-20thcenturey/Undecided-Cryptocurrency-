# Decision 0001: Private payment details, public accounting verification

- **Status:** Accepted as a product requirement; technical design remains open
- **Date:** 2026-12-18
- **Author:** Project owner
- **Reviewers:** Independent cryptographic review pending

## Context and problem

ORBIT's intended users are independent online creators and contributors. The project needs a privacy goal that does not prevent the public from checking whether the network follows its accounting rules.

## Decision

ORBIT should keep individual payment details private by default while allowing anyone to verify that the blockchain's accounting is correct.

This decision establishes a product requirement only. It does **not** decide which transaction fields are hidden, what metadata remains visible, how selective disclosure works, which proof system to use, or whether a specific implementation can meet the requirement safely and affordably.

## Consequences and follow-up

- Define the privacy boundary, including sender, recipient, amount, time, memo, transaction existence, and relationships between creators and supporters.
- Specify which accounting properties public observers must verify without seeing individual payment details.
- Compare well-studied cryptographic approaches and evaluate performance, fee, node-resource, wallet, and recovery effects.
- Threat-model network metadata and off-chain disclosures; ledger privacy alone does not provide complete anonymity.
- Require independent cryptographic review and adversarial tests before any mainnet privacy claim.
- Do not claim this requirement is implemented until the design has been specified, built, tested, and independently reviewed.
