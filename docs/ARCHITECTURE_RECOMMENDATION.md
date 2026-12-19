# ORBIT architecture recommendation (candidate only)

**Status:** approved for evaluation as the leading candidate; not a final protocol or mainnet design. No consensus framework or cryptographic scheme has been selected.

## Recommended direction to evaluate first

Evaluate a **mature BFT-style proof-of-stake framework** for the first ORBIT network design. The project owner approved investigating this as the leading candidate; that approval is not a final consensus choice. This candidate may suit low-cost payments and timely reward distribution. Prefer an existing, well-maintained implementation over writing a new consensus algorithm.

The first concrete stack to evaluate is Cosmos SDK + CometBFT; see [the framework evaluation](FRAMEWORK_EVALUATION.md). It is a candidate only, with privacy, validator independence, economic, and upgrade risks still unresolved.

This candidate is viable only if ORBIT can bootstrap and sustain validators operated by multiple independent people or organizations. A small owner-controlled validator set would not meet the independence goal. If a diverse operator set and a defensible incentive model cannot be established, do not launch a mainnet on this design.

## Privacy is a separate critical design

Consensus does not make payments private. ORBIT's requirement—private individual payment details with publicly verifiable accounting—needs a separate protocol design. Compare mature confidential-transaction or zero-knowledge approaches; do not implement custom cryptography. No scheme is approved here. An independent cryptographic reviewer must examine the design before it is frozen.

## Why not choose the other options immediately?

- **Proof of work:** offers open block production, but energy and hardware costs, mining concentration, variable fees, and confirmation behavior may conflict with the low-cost creator-payment goal.
- **Permissioned/federated consensus:** may be inexpensive and predictable, but it requires users to trust a fixed operator group and so weakens the independent-network goal.
- **BFT proof of stake:** is a plausible low-cost candidate, but creates bootstrapping, stake-concentration, validator-collusion, censorship, and governance risks that must be solved rather than hand-waved.

## Safe next step

The Python ledger is a local JSON product-flow demo; cooperating local writers are serialized with an OS file lock, but it does not implement network consensus or privacy proofs. A separate Go scaffold is used for a narrowly scoped, same-machine, valueless consensus compatibility test with standard SDK modules. Neither implementation decides the payment protocol, privacy-proof approach, public validator model, or economic policy, and the Go scaffold must not be treated as a public testnet. Before a durable testnet, specify and independently review those designs and the test requirements. Keep supply, genesis allocation, and validator rewards undecided until the architecture and economic-security review are complete.

## Approval gate

Before this recommendation becomes an architecture decision, validate the creator/contributor workflow, document the validator model and threat assumptions, and obtain independent review of the consensus/privacy design. This document does not authorize real funds, token distribution, or mainnet deployment.
