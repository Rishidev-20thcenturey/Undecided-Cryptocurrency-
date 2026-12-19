# ORBIT v0.1 build baseline

**Status:** concrete working target for the next engineering milestone. It is a development baseline, not an approved mainnet protocol. Any decision marked “candidate” must be reviewed before production use.

## Product target

ORBIT aims to support transparent, low-cost digital payments and reward distribution for independent online creators and contributors, while keeping individual payment details private and making accounting publicly verifiable. This use case is still awaiting user validation.

## Working technical baseline

| Area | v0.1 working direction | Status / boundary |
|---|---|---|
| Network | Independent sovereign chain; not a token hosted on another chain | Goal; no live network exists |
| Application framework | Cosmos SDK v0.55.2 | First devnet version to evaluate; not a mainnet pin |
| Consensus | CometBFT v0.40.1 (security release; intentionally overrides the v0.40.0 pin declared by SDK v0.55.2), plus Cosmos SDK staking/validator modules for proof of stake | Tested in the disposable scaffold, not selected for mainnet; independent compatibility review remains open |
| State model | Account balances with per-account sequence numbers | Provisional devnet model; replay protection required |
| First transactions | Single transfer and atomic batch payout | Scope hypothesis; validate with creators/contributors |
| Privacy | Private payment details with public accounting proofs | Requirement; proof system not selected or implemented |
| Monetary policy | No mainnet supply, issuance, rewards, or genesis allocation selected | Keep unset until security/economic review |
| Development currency | Faucet-created test units only | Valueless, local/testnet-only; no sale or redemption |
| Fees | No production fee schedule | Current local ledger burns optional test fees only; not an economic decision |

The Cosmos SDK v0.55.2 `go.mod` declares Go 1.26.11 and CometBFT v0.40.0. The disposable scaffold intentionally pins CometBFT v0.40.1 following the [upstream security-release guidance](https://github.com/cometbft/cometbft/releases/tag/v0.40.1), despite the SDK module's older pin. Upstream labels v0.40.1 state-breaking; there is no public ORBIT chain or genesis to migrate. The full Go/devnet workflow tests this scaffold/dependency combination but does not establish independent compatibility or approve a durable testnet/mainnet dependency. This metadata is not a security endorsement.

## Required accounting and safety properties

1. A transfer or batch payout is authorized by the required signing key(s).
2. A transaction cannot spend the same value twice or replay on another chain.
3. Valid transactions preserve value except for issuance, fees, and rewards explicitly defined by the eventual monetary policy.
4. Nodes independently reject invalid signatures, invalid privacy proofs, malformed transactions, and unauthorized issuance.
5. Public observers can verify accounting invariants without learning individual payment details.
6. No GitHub account, Actions workflow, or single operator decides balances or consensus for the public network.

## Planned production-path components

- **Node/application:** Cosmos SDK application and CometBFT integration, pinned to a mutually compatible supported release only after compatibility checks.
- **Validator operations:** independent operator configuration, key separation, upgrades, monitoring, recovery, and incident response. Local processes on one machine do not count as independent operators.
- **Wallet:** client-side key generation/signing, backups and recovery, and no server custody of user keys.
- **Creator payout interface:** batch payout builder and receipt/history tools; exact workflow awaits user validation.
- **Privacy/accounting layer:** an independently reviewed, established proof system. Do not build custom cryptography.
- **Developer interface:** versioned RPC/API only after protocol types stabilize.

## Current code versus this target

The Python package in `orbit/` is a local JSON ledger that exercises signed transfers and batch payouts. Its sidecar OS lock serializes writes from cooperating local processes, but it is useful only for testing product flows and basic invariants; it is **not** the node/application listed above and has no distributed consensus. It has an unauthenticated development faucet, exposes every transaction detail, and lets its operator rewrite the whole file. It must not be reused for real funds or described as the ORBIT network.

## Immediate engineering sequence

1. Independently review the SDK/CometBFT compatibility of the v0.40.1 security-release override; CI on the disposable scaffold is not that review.
2. Turn the privacy requirement and account/batch-payout rules into a versioned protocol spec and test vectors.
3. Obtain independent review before approving consensus/privacy architecture.
4. Use a disposable, same-machine, three-process scaffold only to check SDK wiring and local consensus progress; it does not select a production framework or constitute a public testnet.
5. Before any durable testnet, review validator failures, restarts, network partitions, transaction replay rules, privacy-proof validation, state upgrades, and payout flows.

## Mainnet remains gated

This baseline does not set a ticker, supply, genesis allocation, validator reward, mainnet date, or value claim. No mainnet launch is permitted until diverse independent operators, privacy/accounting security review, economic design, operational readiness, and all roadmap gates are satisfied.
