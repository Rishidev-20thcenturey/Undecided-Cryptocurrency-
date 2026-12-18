# ORBIT protocol requirements outline (superseded for testnet planning)

> **Superseded for V0.1 testnet planning by [ORBIT-L1 Testnet Protocol Specification v0.1](ORBIT_L1_TESTNET_SPEC_V0.1.md).** This earlier outline is retained as background and does not override the versioned testnet specification or approve mainnet rules.

**Status:** requirements outline only. This is not an implementation-ready specification. Transaction model, consensus, cryptographic proof system, fees, monetary policy, and genesis are not selected.

## Scope hypothesis

The first intended workflow is a sender paying one creator/contributor or distributing a reward to multiple recipients. Stage 1 research must determine whether both workflows are needed and what is missing from existing tools.

## Normative requirements to preserve

1. **Authorization:** only a holder of the required signing key(s) can authorize a spend, subject to the eventual transaction model.
2. **No double spending:** a valid transaction cannot spend the same value twice.
3. **Conservation and issuance:** every state transition must preserve value except for issuance explicitly allowed by the published monetary policy and the documented fee/reward rules.
4. **Private details:** individual payment details must be private by default. The exact fields protected and the metadata visible are not yet defined.
5. **Public auditability:** any observer must be able to verify that transactions and state transitions satisfy the published accounting rules without seeing individual payment details.
6. **Independent validation:** each node must validate the same protocol rules locally; GitHub or a central service must not decide balances or transaction validity.
7. **Safe failure:** malformed transactions, invalid signatures/proofs, replayed spends, or unsupported protocol versions must be rejected deterministically.

## Transaction and block formats

**Not specified yet.** The project must decide between account-based and UTXO-style state, nonce/replay handling, transaction serialization, fee representation, block encoding, finality, and upgrade versioning. No production format should be inferred from this outline.

The selected format must state which fields are public, which are confidential, what proof is verified by nodes, how the proof is generated, and what metadata can still leak.

## Consensus and monetary policy

**Not specified yet.** The protocol cannot be implemented safely until consensus assumptions, validator/miner rules, issuance, rewards, and genesis are documented and reviewed. See `CONSENSUS_AND_THREAT_MODEL.md` and `MONETARY_POLICY_DRAFT.md`.

## Required test properties before any public testnet

- Valid payments and reward distributions produce the expected state transition.
- Invalid signatures/proofs, replayed or double-spent value, unauthorized issuance, malformed data, and version mismatches are rejected.
- Public verification checks accounting invariants without revealing fields designated private by the final specification.
- Nodes agree on deterministic state transitions and recover safely from restart, delay, partition, and upgrade tests.
- Test keys and testnet balances have no real-world value.

## Implementation gate

Do not write mainnet code from this outline. First complete user validation, select and review consensus/cryptographic architecture, approve monetary policy/genesis rules, and turn this into a versioned specification with test vectors. Any first implementation is test-only until it passes independent review and public-testnet gates.
