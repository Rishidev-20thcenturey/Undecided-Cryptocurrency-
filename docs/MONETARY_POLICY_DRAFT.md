# Monetary policy and genesis: decision draft

**Status:** no monetary policy is selected. There is no supply, ticker, genesis amount, allocation, presale, or token. This document records options and guardrails, not a final economic design.

## Guardrails

- No hidden allocations or undisclosed premine.
- No sale, fundraising, or value/return claims during planning and testnet work.
- Publish issuance, fees, validator/miner rewards, and any genesis allocation before mainnet.
- Test incentives for concentration, censorship, spam, and long-term network security.
- Do not choose parameters just because a large supply number or low fee sounds attractive in marketing.

## Decisions required

1. Whether supply is capped, continuously issued, or uses another schedule.
2. How blocks are produced and what security budget operators receive.
3. How transaction fees are calculated and distributed, including whether any part is burned or reserved.
4. Whether a genesis allocation is necessary, who receives it, vesting/lock rules, and how it is disclosed.
5. How privacy proofs affect transaction size, verification costs, and fees.
6. How the system behaves if usage or the value of the native asset is low or highly volatile.

## Models to compare

### Fixed cap

A published maximum supply can make issuance easier to reason about, but it does not by itself fund long-term network security. The fee market and any initial distribution still need a defensible design.

### Ongoing issuance

Issuance can fund validators/miners over time, but may dilute holders and can concentrate control if rewards flow to large operators. The schedule and recipient rules must be public and tested.

### Fee-funded security

Relying more heavily on transaction fees avoids continual issuance but may leave security underfunded when activity or fees are low, and can conflict with the low-cost goal.

These are simplified design families, not complete proposals. Hybrid models have their own trade-offs.

## Genesis principles

A genesis file must be reproducible and publicly verifiable. Any initial balances or allocations must have a complete public rationale and rules; no allocation should be implied by a marketing document. The project should not set a genesis supply until the consensus/security budget and intended payment flow are understood.

## Current recommendation

Keep supply, genesis balances, rewards, and fee parameters **undecided** until Stage 1 user evidence and Stage 3 architecture/threat modeling exist. Continue the existing no-hidden-allocation and no-presale guardrails. This monetary policy is a high-impact decision for the owner and requires independent economic/security review before mainnet.
