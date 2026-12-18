# Candidate framework evaluation: Cosmos SDK + CometBFT

**Status:** first-pass research for the owner-approved BFT proof-of-stake candidate. This is not a final architecture selection, security audit, or deployment recommendation.

**Research snapshot:** GitHub repositories and release metadata checked on 2026-12-18. Upstream claims below are project descriptions, not independent evidence of security.

## Candidate combination

- [Cosmos SDK](https://github.com/cosmos/cosmos-sdk) is an Apache-2.0 modular framework for building application-specific Layer 1 chains. Its repository describes CometBFT as its recommended consensus engine.
- [CometBFT](https://github.com/cometbft/cometbft) is an Apache-2.0 Byzantine-fault-tolerant state-machine replication engine. Its repository describes deterministic consensus and a modular application interface.
- The Cosmos SDK documents an `x/staking` module for native-token validators/delegations and an `x/slashing` module for penalties. Those mechanisms still need their parameters, assumptions, and failure behavior reviewed for ORBIT.

At the research snapshot, the repositories were active and their latest published tags were CometBFT `v0.40.1` and Cosmos SDK `v0.55.2`. The SDK `v0.55.2` `go.mod` declares Go `1.26.11` and CometBFT `v0.40.0`, while the [CometBFT `v0.40.1` release](https://github.com/cometbft/cometbft/releases/tag/v0.40.1) carries security fixes and recommends that chains upgrade; upstream also labels it state-breaking. ORBIT's disposable scaffold now intentionally overrides the SDK's older dependency pin and runs the full Go/devnet workflow against `v0.40.1`. This does not establish independent compatibility or migration safety; no public ORBIT network/genesis exists, and independent review remains open. The upstream version metadata is not a security endorsement or proof the pair is suitable for ORBIT.

## Why this is worth evaluating

It provides a concrete route to a sovereign application-specific chain without writing consensus from scratch. The stack has documented building blocks for validator-set changes and staking, which map to the BFT proof-of-stake candidate.

## Main risks and missing pieces

- The framework does **not** meet ORBIT's payment-privacy requirement by itself. A separate confidential-transaction or zero-knowledge design is needed, and no custom cryptography should be written for mainnet.
- A native staking token, validator admission, genesis distribution, rewards, slashing, and recovery create important economic and governance decisions that remain open.
- A BFT validator set can censor transactions or halt finality if control is concentrated or enough validators fail/collude. Multiple independent operators and explicit fault assumptions are essential.
- A modular framework reduces some implementation work but still leaves substantial application, wallet, upgrade, monitoring, and security-engineering work.
- “Active project,” version tags, upstream usage claims, and Apache licensing are not proof that an ORBIT-specific design is secure or inexpensive to operate.

## Next evaluation tasks

1. Independently review the official compatibility guidance for ORBIT's v0.40.1 override of the SDK v0.55.2 module pin; the disposable scaffold's passing CI is not compatibility approval.
2. Build a dependency and threat-model review with an independent reviewer before approving the architecture.
3. A minimal, valueless same-machine scaffold may be used only to check SDK wiring and local consensus progress. It uses standard modules and does not settle the transaction/privacy model or validator assumptions; do not treat it as a public testnet.
4. Before a durable testnet, document and review the transaction model, privacy approach, validator assumptions, node requirements, upgrade behavior, and failure recovery.
5. Do not add privacy functionality by forking or adapting a cryptographic module until its maintenance, license, security history, and independent review are checked.

**Conclusion:** Cosmos SDK + CometBFT is the first concrete stack to evaluate, not an adopted design. If the operator model or privacy requirements cannot be met safely, reject this candidate rather than weakening the project goals.
