# Consensus options and initial threat model

**Status:** BFT-style proof of stake is approved as the leading candidate to evaluate (see [Decision 0002](decisions/0002-bft-pos-evaluation.md)); no consensus algorithm, framework, validator policy, or mainnet architecture has been selected. The Stage 3 architecture must be reviewed independently before approval.

## Requirements to evaluate

ORBIT's stated goals are low-cost digital payments, creator/contributor rewards, private individual payment details, publicly verifiable accounting, and operation by multiple independent node operators. A consensus mechanism alone does not provide privacy; that requires a separate, carefully reviewed cryptographic design.

## Consensus families

| Option | Potential strengths | Main trade-offs and risks | Fit to ORBIT (initial view) |
|---|---|---|---|
| Proof of work (PoW) | Open block production; security is tied to external computational cost; no staking token needed to enter as a miner. | Energy and hardware costs; mining pools can concentrate power; probabilistic confirmation and reorganization risk; low fees and high throughput are not guaranteed. | Worth comparing if permissionless block production is the primary value, but it does not automatically meet low-cost or privacy goals. |
| Proof of stake with BFT-style finality | Can provide low-energy operation and fast finality; mature frameworks may offer predictable validation rules. | Requires a validator admission and incentive model; stake or initial validator concentration can undermine independence; collusion, censorship, key compromise, and upgrade governance need careful treatment. | A candidate to evaluate for low-cost payments, only if a diverse, independently controlled validator set can be bootstrapped and maintained. |
| Permissioned or federated validators | Simpler coordination, predictable performance, and low operating cost. | Users must trust a known group; censorship and collusion risks are concentrated; it may not satisfy the independent, public-network goal. | Useful as a development network or explicit federation, but not a match for an unrestricted independent network unless the trust trade-off is accepted openly. |

**Preliminary recommendation:** compare mature, reviewed implementations rather than inventing consensus. Evaluate a BFT proof-of-stake framework first for the low-cost/finality goal, but do not select it unless the project can explain validator independence, bootstrapping, incentives, and failure recovery. If ORBIT cannot support a diverse operator set, it should not claim that the network is independently operated.

This is a recommendation to investigate, not an approved architecture.

## Initial threat model

### Assets to protect

- Correct balances and accounting; no unauthorized issuance or double spending.
- Confidentiality of individual payment details and wallet secrets.
- Availability and consistent transaction ordering/finality.
- Integrity of releases, protocol changes, and genesis parameters.
- Users' ability to independently verify the rules and network state.

### Adversaries and failure cases

- Sybil operators, colluding validators/miners, censorship, reorganization, or consensus capture.
- Network attackers that delay, partition, eclipse, or selectively relay messages.
- Spam and denial-of-service attempts that raise fees or prevent payouts.
- Malicious or compromised wallet/node software, dependencies, build pipeline, or release keys.
- Observers correlating transaction timing, network metadata, public identities, and off-chain payment information.
- Governance capture, unauthorized upgrades, hidden allocations, or an implementation bug that creates or destroys value.

### Required controls to design and test

- Independent node operation and explicit fault assumptions for consensus.
- Publicly verifiable state/accounting proofs that reject invalid state transitions.
- Privacy threat model covering ledger contents and metadata leakage; no anonymity claims based only on pseudonymous addresses.
- Reproducible builds, reviewed releases, secure key handling, and a vulnerability-response process.
- Adversarial tests for partitions, invalid proofs/transactions, spam, upgrades, and recovery.

### Limits

Ledger privacy does not inherently hide IP addresses, timing patterns, compromised endpoints, voluntary disclosures, or information exposed by exchanges. No consensus design can guarantee low fees or safety without a viable operator and security model.

## Approval gate

Do not freeze consensus or privacy architecture until the use case is validated, the assumptions and trade-offs are written down, and an independent reviewer with relevant expertise has examined the design.
