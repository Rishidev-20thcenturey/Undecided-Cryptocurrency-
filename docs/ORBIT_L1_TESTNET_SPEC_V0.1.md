# ORBIT-L1 Testnet Protocol Specification v0.1

- **Status:** decision draft; not yet owner-approved or implementation-ready.
- **Scope:** a proposed, valueless public testnet only. This document does not specify or authorize a mainnet, real-value asset, token sale, or production security claim.
- **Draft date:** 2026-12-18.
- **Working name:** ORBIT-L1; ORBIT remains a working project name, not a finalized brand or ticker.

This is the first versioned specification draft for the testnet work. It turns the current scaffold and stated goals into a small, testable target while keeping unapproved protocol choices visible. It is deliberately not a feature roadmap.

## 1. How to read and approve this draft

The labels below distinguish facts from proposed decisions:

- **Current fact** — directly visible in the repository or its passing CI checks. It describes the current scaffold, not a guarantee about a future network.
- **Proposed** — a recommended testnet rule that still needs explicit owner approval.
- **Open / blocker** — no value or rule is selected. It must be resolved before the affected behavior can be implemented or the public testnet can launch.
- **Out of scope** — must not be added to this milestone without a new reviewed decision.

Once approved, **MUST**, **MUST NOT**, **SHOULD**, and **MAY** are normative terms for the valueless testnet profile only. A `TBD` or **Open / blocker** is not an implementation default. Do not silently inherit a Cosmos SDK, CometBFT, or node-configuration default as a protocol rule.

V0.1 is ready for approval only when every decision needed to implement the testnet profile has a recorded value or an explicit, approved deferral, the parameter register in §12 is complete for that profile, and the owner has approved the resulting version. Mainnet-only decisions may remain open if the testnet boundary is explicit and the mainnet gate remains closed. Until approval, this document is a decision draft—not permission to expose the current devnet to the internet.

## 2. Goals and non-goals

### Goals

The testnet protocol and node operation should make it possible to:

1. Reproduce the same genesis and deterministic state transitions from published inputs.
2. Verify account transfers, validator state, block commitments, and protocol parameters independently.
3. Restart a node, restore or resynchronize its state, and establish that it has caught up to the same committed chain.
4. Run validators and query services under independent operators, without GitHub Actions or one maintainer's machine being part of consensus.
5. Report failures plainly and recover through a documented process rather than an undocumented state rewrite.

### Non-goals for V0.1

- A mainnet protocol, token economics, market value, exchange/listing plans, or a launch date.
- Privacy, confidential transactions, zero-knowledge proofs, or claims that the current transparent bank module hides payment details. The repository's privacy aspiration remains unimplemented and requires a separate reviewed design before any privacy claim.
- Custom payout, DEX, bridge, smart-contract, identity, governance, or lending modules.
- A new consensus algorithm, custom cryptography, or custom transaction encoding.
- A production wallet, explorer, or service-level guarantee.

These non-goals are deferrals, not a change to the project's long-term destination. The final goal remains an active social currency used for real transactions on an independently operated public network, in the broad category of public native cryptocurrencies such as Bitcoin and Ether. That analogy is not a promise of equivalent technology, adoption, market value, or safety. Reaching that final step remains conditional on the later protocol, implementation, independent-testnet, security, reliability, and legal gates; this testnet specification does not authorize it.

The proposed first payment scope is ordinary account-to-account transfers using the standard Cosmos SDK bank transaction. Whether creator batch payouts belong in a later protocol version remains open; they are not part of this V0.1 testnet profile.

## 3. Protocol boundary and current implementation facts

The current Go application is a disposable Cosmos SDK scaffold. It wires the standard `auth`, `bank`, `staking`, `slashing`, `evidence`, `consensus`, and `genutil` modules. It does not wire `mint`, `distribution`, `gov`, a custom payout module, or privacy proofs. Its local denomination is `utest`; the configured Bech32 prefixes are `orbit`, `orbitvaloper`, and `orbitvalcons`.

The current local smoke test uses three validator processes on one machine. CI now checks advancing consensus, peer connectivity, committed-height bank queries, and a small ordinary bank transfer. The committed-store regression test queries 30 heights. Passing CI establishes only that the enumerated tests matched their expectations for the tested code and fixtures; it does **not** establish behavior outside those cases, protocol security, independent operation, production recovery, decentralization, architecture approval, or an independent security review.

The current code pins Cosmos SDK `v0.55.2` and CometBFT `v0.40.1`. The SDK's `v0.55.2` `go.mod` declares CometBFT `v0.40.0`; this scaffold intentionally overrides that pin following the [CometBFT `v0.40.1` security-release guidance](https://github.com/cometbft/cometbft/releases/tag/v0.40.1). Upstream labels `v0.40.1` state-breaking. With no public ORBIT network or production genesis, the disposable scaffold can be tested on the upgraded dependency without implying a live-chain migration or independent compatibility approval. This pair is a tested candidate, not a final mainnet or public-testnet dependency approval. The local smoke profile uses `pebbledb` for application state because historical queries must work for untouched/empty module stores. Database backend is an implementation and operations choice, not an account or consensus rule.

## 4. Chain identity and genesis

### Proposed testnet rules

1. Each public testnet incarnation MUST have a unique, published `chain_id`. A reset or incompatible genesis MUST receive a new `chain_id`; local IDs MUST NOT be reused as a public-testnet identity.
2. The testnet's only native unit SHOULD remain `utest`, with balances that are valueless, non-redeemable, and not transferable to a mainnet. The string `ORBIT` MUST NOT be represented as a ticker, price, or real asset by this specification.
3. Genesis MUST be generated from a public, version-controlled parameter/allocation manifest and deterministic tooling. The exact genesis file and its cryptographic hash MUST be published before validators start.
4. Every operator MUST verify the same genesis hash, chain ID, software release, and parameter set before joining. No operator may introduce private genesis balances or undisclosed validator power.
5. Genesis validator public keys and test allocations MUST be auditable. Private validator keys MUST be created and kept by their operators; they MUST NOT be committed to the repository or CI.
6. The app-state module list and every module parameter MUST be explicit in the published genesis. A later SDK default change MUST NOT silently change the protocol.
7. If a public faucet is offered, it SHOULD use a dedicated ordinary account funded by a finite, explicitly published genesis allocation. It MUST distribute only by ordinary bank transfers from that account's existing balance and MUST NOT mint or invoke an issuance exception. The allocation amount, eligibility, per-recipient limits, service controls, and any later funding policy remain open and require approval. No automatic refill is implied.

### Current values that are not public-testnet decisions

- The smoke script uses local chain ID `orbit-devnet-local-1`; the app regression test uses `orbit-store-version-test`.
- The smoke script currently allocates `1,000,000,000 utest` to each of three temporary validator accounts and self-bonds `100,000,000 utest` per validator.
- These values, addresses, keys, and the local genesis are test fixtures only. They are **not** approved public-testnet allocations. The proposed public-testnet faucet source is one finite, genesis-funded account whose distributions cannot exceed its existing balance; its address, amount, eligibility, limits, service controls, and any later funding policy remain open.
- The current Bech32 prefixes are candidate test values only. The public testnet prefixes must be recorded explicitly before genesis; they do not select a final project name or mainnet address format.

### Genesis acceptance

- Independent operators can build the genesis from the published manifest and obtain the identical hash.
- The manifest enumerates every funded address, amount, validator public key, self-bond, module parameter, and genesis time/height input.
- No real keys, user data, hidden allocations, or mainnet balance claims appear in the testnet genesis.
- A genesis change after publication is treated as a new testnet incarnation with a new chain ID and archived prior manifest.

## 5. Accounts and transactions

### Proposed baseline

1. The application uses an account-based state model and standard Cosmos SDK account and bank modules. A user's account is identified by a Bech32-encoded account address; a standard `bank` `MsgSend` is the V0.1 payment operation.
2. Transactions use the SDK's versioned protobuf transaction envelope and configured signing/verification code. No ORBIT-specific transaction serialization or custom cryptography is introduced in V0.1.
3. A signed transaction MUST be bound to the intended chain ID and account state. Account number and sequence MUST be checked by every validating node; wrong-chain, wrong-sequence, malformed, or incorrectly signed transactions MUST be rejected deterministically.
4. A committed transfer MUST debit and credit the exact requested `utest` amounts, subject to the published fee rule and recipient/account validation. A user transaction MUST NOT create funds. Under the proposed faucet model, faucet disbursements are ordinary transfers from an account funded in genesis and cannot exceed its current balance. No mint or distribution module is enabled in the current V0.1 scope.
5. All payment fields exposed by the standard bank transaction are public on this testnet. No privacy guarantee is made.
6. V0.1 supports ordinary transfers and the standard staking/validator messages needed to operate the testnet. Other message types are out of scope unless added by a reviewed version change.

### Decisions required before transaction conformance tests can be frozen

- Accepted public-testnet key types and signing modes. The current test uses a secp256k1 key, but that alone does not define the complete accepted key/sign-mode set.
- Exact transaction-size limit and memo policy.
- Whether a transaction that passes ante checks but fails message execution consumes its sequence and/or fee. This MUST match the implementation and be covered by vectors.
- Exact ordinary transaction-fee calculation, minimum gas price, fee recipient/disposition, and behavior for insufficient fees.
- Whether ordinary public-testnet transactions use `utest`-denominated zero fees or a nonzero test fee. The local smoke test's `0utest` fee is not automatically the public-testnet fee policy.
- The separate validator consensus-key-rotation fee proposal is recorded in §6 and D-06; it does not resolve or imply the ordinary transaction-fee policy.

**Current SDK delivery behavior, implementation fact rather than an owner decision:** The app-level lifecycle test exercises the standard SDK ante handler and BaseApp delivery path. Decode failures and ante failures (including invalid signatures, wrong chain/account data, replayed or skipped sequences) leave the fee and sequence unchanged. Once ante succeeds, its fee and sequence effects persist even if message execution fails; the message's state writes are reverted. A successful nonzero ordinary fee currently reaches `fee_collector` through the SDK default handler, as also described in §6. These are tested implementation semantics, not approval of D-03 failure policy or D-05 fee amount, minimum gas price, routing, or disposition; those decisions remain open.

### Transaction conformance acceptance

A reference vector set MUST include valid and invalid signatures, wrong chain ID, wrong account number, repeated and skipped sequences, insufficient balance, blocked module recipients, malformed transactions, fee/gas boundary cases, and message-execution failure. Independent implementations MUST agree on accept/reject result, sequence/fee effects, and committed balances for each vector.

## 6. Blocks, gas, and fees

### Rule requirements

- CometBFT orders and commits blocks; the application deterministically validates and applies the transactions in each block.
- Each transaction MUST declare a gas limit and fee according to the finalized transaction format. Each node MUST enforce the same gas accounting and block limits.
- The published network profile MUST specify block maximum bytes, block maximum gas, maximum transaction bytes, gas schedule/version, minimum gas price, fee handling, and relevant CometBFT timing/evidence parameters. Exact units and whether a limit is inclusive MUST be stated.
- Validators MUST reject transactions and blocks that exceed those limits. Nodes with different parameter sets MUST NOT silently participate as though they were protocol-compatible.

### Fee collection is distinct from validator rewards

Ordinary transaction-fee amount, minimum gas price, collection destination, and disposition remain open under D-05. Charging or collecting an ordinary transaction fee does not itself compensate validators; the current application has no distribution/reward module, and this draft promises no validator rewards or ordinary transaction-fee sharing or burning. If nonzero ordinary fees are selected, the approved profile MUST state their exact destination and disposition, and tests MUST verify resulting balances and supply effects. No SDK default is adopted as an implicit ordinary-fee or reward policy.

**Current implementation fact, not a D-05 decision:** `app.setAnteHandler` calls the Cosmos SDK standard `ante.NewAnteHandler` without a custom fee handler. In SDK `v0.55.2`, its default fee decorator sends any nonzero ordinary transaction fee to the `fee_collector` module account. The current smoke transaction pays `0utest`, so it does not exercise that path. This default routing is not owner-approved policy; it does not burn fees or distribute validator rewards, and it must not be relied on for a public profile while D-05 is open. See the SDK [`ante.go`](https://github.com/cosmos/cosmos-sdk/blob/v0.55.2/x/auth/ante/ante.go) and [`fee.go`](https://github.com/cosmos/cosmos-sdk/blob/v0.55.2/x/auth/ante/fee.go).

The validator consensus-key-rotation fee is a separate staking-module charge, not an ordinary transaction's ante/gas fee. The V0.1 proposal is a `KeyRotationFee` of `1,000,000 utest` (the proposed staking/bond denomination) for each accepted `MsgRotateConsPubKey`, debited from the validator operator's account when the request is submitted and burned by `x/staking` through its dedicated `KeyRotationFeePoolName` module account. It is not sent to the ordinary `FeeCollector` and is not a validator reward. The amount and burn disposition are proposed—not owner-approved—and require an explicit genesis value and D-06 approval. The Cosmos SDK `v0.55.2` default is the current scaffold's source, not an implicit protocol decision. A behavior test MUST verify the operator debit, supply reduction, and separation from the ordinary fee collector.

### Current local test values

The smoke test signs one `5utest` transfer with a `200000` gas limit and `0utest` ordinary transaction fees. This is a smoke-test command line, not an approved block limit, general gas schedule, or public ordinary-fee policy. Because the local transfer fee is zero, this smoke test does not exercise ordinary fee collection or its disposition. Separately, the current app's default staking genesis parameter is `KeyRotationFee = 1000000utest`; the staking module burns that special fee through `KeyRotationFeePoolName`, and the app behavior test checks the debit and supply reduction. This key-rotation proposal does not select ordinary fees, rewards, or their disposition. No public ordinary-fee or anti-spam design is currently selected.

### Block/fee acceptance

- All public-testnet parameters are explicit in genesis or a versioned configuration whose hash is published.
- Boundary tests cover exactly-at-limit and over-limit blocks and transactions.
- Nodes agree on gas used, fee charged, fee destination/disposition, and resulting state for the same transaction vector.
- Fee conformance tests MUST distinguish ordinary transaction-fee collection from validator compensation and from the separate staking key-rotation fee. Any proposed reward or burn behavior requires an explicit rule, implementation, and tests before it may be promised; the D-06 key-rotation proposal is tested separately and does not select ordinary fee disposition.
- If zero fees are selected, the testnet launch plan MUST include non-protocol abuse controls for public RPC/faucet services and must state that these controls do not change consensus validity.

## 7. Validators, staking, and slashing

### Proposed testnet model

1. The leading testnet consensus candidate is Cosmos SDK staking/validator state with CometBFT BFT consensus. This is the current scaffold direction, not an approved mainnet consensus decision.
2. The initial public testnet target is **at least four independently operated validators**. Four is a useful initial failure-test target; it is not proof of decentralization, security, or a permissionless network.
3. A validator operator controls its own machine, signing key, upgrade decision, and recovery process. Two validator identities controlled by one operator count as one operator when assessing independence and voting-power concentration.
4. The current application has staking, slashing, and evidence modules but no mint or distribution/reward module. V0.1 MUST NOT imply inflation or validator rewards. Ordinary fee collection, if selected, does not itself compensate validators; no ordinary transaction-fee sharing or burning is promised. The separate proposed validator key-rotation fee and staking-module burn are specified in §6 and D-06. Any reward design requires a separately reviewed specification and implementation change.
5. The consensus profile MUST publish the voting-power quorum and fault assumptions. For a BFT profile, safety claims MUST be limited to the documented Byzantine voting-power assumption; node count alone is insufficient.

### Staking parameters still open

The public-testnet genesis must explicitly set the bond denomination, minimum self-delegation, minimum validator stake, validator set limit, voting-power update timing, unbonding period, evidence age, downtime/slashing rules, double-sign penalties, jail/un-jail behavior, and any relevant staking limits. The current local self-bond amount is not a protocol parameter.

### Validator acceptance

- At least four distinct operators start from the same verified genesis and publish their software/configuration identity.
- Each validator can connect to peers, commit the same chain, restart, and catch up without importing an unverified state.
- Failure tests are performed by voting power, not merely by number of nodes: progress with more than the required quorum; no conflicting commits; no progress when quorum is unavailable.
- Operator ownership and voting power are published for the testnet. A proposed launch gate is that no single operator controls one-third or more of voting power; the owner must approve this threshold before it is used.

## 8. Upgrade authorization and recovery

### Current limitation

There is no on-chain governance module and no production upgrade authority. The current consensus-parameter authority is an unallocated module address; it is not an operational upgrade process. The current scaffold MUST NOT be treated as having an administrator, recovery key, or safe upgrade mechanism.

### Proposed testnet process

- Every release MUST identify the source revision, dependency versions, build instructions, artifact checksums, protocol version, and migration/upgrade notes.
- A protocol-changing release MUST specify the activation method/height, the exact operator action, the expected app-state transition, and a rollback-or-halt decision. Operators MUST receive the release and compatibility notice before activation.
- The authorization threshold and who may publish an upgrade remain open (D-07). V0.1 does not invent an on-chain vote or grant unilateral authority to a single maintainer. V0.2 may test ordinary node and database recovery, but MUST NOT treat that as an approved protocol-upgrade or public-reset procedure. Upgrade, failed-upgrade/rollback, activation, and public-reset exercises are deferred to V0.3 and MUST NOT be represented as approved until D-07 is explicitly resolved.
- A node recovering from disk loss MUST be able to resynchronize from peers or restore a verifiable snapshot, then check its height and app hash against independent nodes before serving queries or signing blocks.
- If a release causes incompatible state or the network cannot safely recover, operators MUST halt and publish the incident. No party may silently rewrite committed history. If the testnet is reset, publish a new chain ID and preserve the previous genesis, software versions, and incident record.
- Validator signing keys require operator-controlled secure backups and a documented compromise/replacement procedure. Keys must never be copied into GitHub, CI, or a shared project-controlled keyring.

### Recovery acceptance

V0.2 recovery exercises MUST cover process restart, host restart, loss of local application data, delayed/offline validator catch-up, snapshot verification, and signing-key compromise response. These exercises do not require an upgrade authority. An upgrade, failed-upgrade/rollback, activation, or public-reset drill is deferred to V0.3 and MUST occur only after D-07 is recorded and approved; while D-07 remains unresolved, those drills and public launch remain blocked. Each exercise records the last verified height/app hash, operator actions, recovery time, and any data loss. Exact recovery-time objectives remain open until operators and hardware are known.

## 9. RPC and historical data architecture

### Interfaces

- The current SDK application exposes standard Cosmos SDK module query/transaction services through gRPC and REST gateway, plus CometBFT RPC for node/block operations. The CLI is an operator/developer interface, not a stable network API guarantee.
- V0.1 SHOULD retain standard versioned Cosmos interfaces and avoid a custom API unless a demonstrated requirement cannot be met by them.
- Public query nodes MUST identify chain ID, app/software version, latest height, and earliest retained query height. Public endpoints MUST NOT expose unsafe/admin RPC methods.
- Validator signing processes SHOULD NOT be the only public RPC service. Public RPC access should be isolated, rate-limited, monitored, and documented separately from consensus peer access.

### Historical state

- A query that specifies a committed block height MUST return state for that height or an explicit future/pruned/not-found error. It MUST NOT silently return the latest state instead.
- The network profile MUST distinguish validator/full nodes, pruned public RPC nodes, and archival providers. Retention period, archive count, snapshot interval, snapshot format, and published query SLA remain open.
- A public-testnet launch plan SHOULD include at least two independently operated archival/query providers. This is a proposed availability target, not a current service.
- Any snapshot MUST include chain ID, height, app hash, software/state format version, and a verifiable manifest. An operator must be able to validate it against a trusted committed header or independently synced node.
- The current local application-state backend is Pebble to keep empty IAVL roots queryable in the tested history path. A future backend is acceptable only after the same historical-query conformance tests pass.

### RPC acceptance

- Queries pinned to the same committed height return the same response from independent nodes, including after restart and catch-up.
- APIs report earliest/latest heights and fail explicitly when the requested history is unavailable.
- A client can discover chain ID and version and detect that it is connected to the wrong network.
- Every public REST/gRPC query-serving node MUST configure a finite (`query-gas-limit > 0`) per-query gas limit; the Cosmos SDK default of zero is unbounded. The value is a node-operations setting, not a consensus parameter, and MUST be selected from representative and resource-intensive query tests against the expected state size and node budget. Deployment acceptance MUST verify the effective startup configuration and exercise the chosen limit. No public limit is selected by this decision draft.
- Public RPC, archival access, rate limits, TLS/endpoint policy, and support expectations are documented before public users are invited.

## 10. Multi-operator testnet requirements and launch gate

A public testnet is not ready merely because local CI is green. Before public launch, the following MUST be demonstrated:

1. Four or more validator operators control distinct machines and signing keys; no single maintainer's laptop, GitHub account, or CI workflow is needed for block production.
2. Operators independently verify the release artifacts, configuration, genesis manifest, chain ID, and genesis hash.
3. Peer discovery and synchronization work across operator networks and failure domains; operators can restart and catch up.
4. The network passes quorum-aware outage and partition tests, including a loss of one validator where voting power permits continued progress, a no-quorum case where commits stop, and recovery after connectivity returns.
5. Transaction vectors, block/gas boundaries, finite public query-gas configuration and resource-acceptance tests, historical queries, restart/recovery, and the approved upgrade procedure pass on independent nodes.
6. Monitoring and alerting cover consensus height, peer health, disk/database health, RPC reachability, app hash disagreement, and upgrade status.
7. An operator runbook, incident channel, public endpoint inventory, snapshot/archive instructions, vulnerability contact, and a testnet reset procedure are published.
8. All test balances are described as valueless and non-redeemable. There is no sale, price promise, user-fund request, or claim that four validators establish decentralization.

A public testnet remains experimental after these checks. A passing testnet is not a security audit or authorization to launch a mainnet.

## 11. Decision register — resolve each item by its listed gate

| ID | Decision | Current status | Required before |
|---|---|---|---|
| D-01 | Public testnet chain ID, public Bech32 prefixes, and network name | Open; local values are not reusable by default | Genesis freeze |
| D-02 | Public testnet allocation manifest, faucet funding model, and genesis validator self-bond | Proposed: dedicated finite genesis-funded faucet account, disbursing only from its existing balance; amount, controls, validator allocations, and self-bond remain open | Genesis freeze |
| D-03 | Account key types, accepted sign modes, transaction/memo limits, and failure/sequence semantics | Open | Transaction vectors |
| D-04 | Block timeouts, max block bytes/gas, max tx bytes, and gas schedule | Open | Implementation profile |
| D-05 | Ordinary transaction minimum gas price, fee collection/disposition, and anti-spam policy | Open; standard SDK ante code currently routes any nonzero ordinary fee to `fee_collector`, but this is an implementation default, not owner-approved policy; local zero-fee setting is not inherited; no ordinary-fee reward, sharing, or burn is promised | Public RPC/testnet launch |
| D-06 | Staking, validator admission/set limit, unbonding, evidence age, slashing, jail, and consensus-key-rotation fee parameters | Open; proposed `KeyRotationFee = 1,000,000 utest` per accepted rotation message, burned by the staking module; owner approval and an explicit genesis value are still required; other SDK defaults are not protocol values | Genesis freeze |
| D-07 | Upgrade publisher/authorization threshold, activation procedure, and emergency halt/reset policy | Open; no on-chain governance or authority exists; V0.2 upgrade/reset drills are deferred until approved | Before V0.3 protocol-upgrade, activation, failed-upgrade/rollback, and public-reset drills; before public independent testnet |
| D-08 | RPC API versions, archive/pruning roles, retention period, snapshot cadence, and service expectations | Open | Public RPC launch |
| D-09 | Exact software/dependency release profile and independent compatibility review | Tested candidate: SDK v0.55.2 + CometBFT v0.40.1 (overriding the SDK go.mod pin after the CometBFT security release); independent compatibility review remains open | V0.2 public-testnet build |
| D-10 | Whether a privacy feature is required before any later mainnet and its threat model/proof system | Open; no privacy implementation exists | Mainnet design/review |
| D-11 | Whether the first testnet remains transfer-only or adds creator batch payouts | Proposed transfer-only; user validation remains pending | V0.2 scope freeze |

No mainnet supply, ticker, initial distribution, validator rewards, or market value is defined by this register or this specification. Those topics require a separate reviewed monetary-policy decision.

## 12. V0.1 parameter register

Complete this table in the approved revision. Values must include units, source, and whether they are genesis-time immutable or governance/upgradable.

| Parameter | Proposed/current value | Status |
|---|---|---|
| Testnet chain ID | TBD; unique per testnet incarnation | Blocker D-01 |
| Account Bech32 prefix | Candidate `orbit` | Blocker D-01 |
| Validator/operator prefixes | Candidate `orbitvaloper`, `orbitvalcons` | Blocker D-01 |
| Test denomination | Candidate `utest`; valueless/non-redeemable | Owner approval required |
| Test allocations/faucet | Proposed dedicated genesis-funded faucet account; ordinary transfers only from existing balance; amount and controls TBD | Blocker D-02 |
| Chain/app versions | Current tested candidate Cosmos SDK `v0.55.2`, CometBFT `v0.40.1`; independent compatibility review remains open | Blocker D-09 |
| Public validator target | At least four independent operators | Proposed initial test target |
| Ordinary fee collection/disposition, gas, and block limits | TBD; ordinary fee collection does not imply validator reward or burning | Blockers D-04, D-05 |
| Validator consensus-key-rotation fee | Proposed `KeyRotationFee = 1,000,000 utest` per accepted rotation message; burned by `x/staking` from the validator operator's account; set explicitly in genesis; owner approval pending | Blocker D-06 |
| Staking/slashing/evidence parameters | TBD | Blocker D-06 |
| Upgrade authority and activation policy | TBD; no on-chain governance in current app; upgrade/reset drills deferred until D-07 is approved | Blocker D-07 |
| Historical retention and snapshot policy | TBD | Blocker D-08 |
| Privacy | Not implemented; no privacy claim | Out of scope for testnet; mainnet blocker D-10 |

## 13. Versioned acceptance gates

### V0.1 — Specification

- The owner approves the testnet-only scope and every decision needed to implement that profile; later-stage items have an explicit deferral and blocker.
- The parameter register in §12 has no unresolved values needed by the V0.2 testnet implementation.
- Transaction, genesis, consensus, recovery, and RPC rules have deterministic tests or conformance vectors.
- An independent reviewer can identify the security assumptions, failure cases, and remaining risks without guessing.
- Mainnet-only topics, including monetary policy and privacy design, remain explicitly unapproved and cannot be inferred from testnet parameters.

### V0.2 — Implementation and hardening

- Implement only the approved V0.1 rules; do not add unrelated modules.
- Pass deterministic valid/invalid transaction and genesis vectors.
- Test sequence/replay behavior, fees/gas, malformed inputs, block boundaries, and state invariants.
- Test process/host restart, resynchronization, database recovery, and historical queries. Defer protocol-upgrade and public-reset drills until V0.3 after D-07 is explicitly approved; ordinary recovery tests do not establish upgrade authorization.
- Test network interruption and quorum loss/recovery; record the expected and observed outcomes.
- Keep test assets valueless; publish the exact build and dependency versions.

### V0.3 — Independent testnet

- Meet the four-operator initial target on independently controlled machines.
- Verify genesis/release reproducibility, peer discovery, synchronization, validator outage, partitions, monitoring, public RPC, archival queries, and recovery.
- Resolve D-07 before any protocol-upgrade, activation, failed-upgrade/rollback, or public-reset drill; then verify the approved procedure on independent nodes. If D-07 remains open, these drills and public launch remain blocked.
- Publish operator documentation, incidents, configuration, test results, and known limitations.
- Do not describe this milestone as proof of decentralization or production safety.

### V0.4 — Security and reliability

- Obtain independent security/protocol review appropriate to the code and threat model.
- Perform performance/load testing and repeated recovery/upgrade exercises.
- Resolve critical and high-severity findings or explicitly block the next launch gate.
- Publish operational docs and remediation status. A review reduces risk; it does not guarantee safety.

## 14. Change control

Changes to account validity, transaction encoding/signatures, fees, gas, consensus, staking/slashing, genesis interpretation, upgrades, or historical-query guarantees are protocol changes. Each requires a written proposal, compatibility impact, tests/vectors, and review. Accepted changes produce a new specification revision and, when necessary, a new testnet chain ID. Implementation behavior must not silently override this specification.

## 15. Explicitly deferred

The following remain outside V0.1 and must not be implied by it: mainnet identity or genesis, native-asset ticker/supply/value, issuance, validator rewards, ordinary transaction-fee sharing or burning, sale or allocation to real people, privacy proofs, custom batch payouts, governance module, bridge, DEX, smart contracts, production wallet custody/recovery, guaranteed performance/fees, and any launch date. The proposed staking-module burn of the separate validator key-rotation fee is the explicit exception described in §6; it does not define ordinary fee disposition.
