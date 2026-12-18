# Privacy and public auditability

**Status:** product requirement recorded in [Decision 0001](decisions/0001-privacy-and-public-accounting.md); no protocol or cryptographic design has been selected, implemented, or independently reviewed.

## Requirement

ORBIT should keep individual payment details private while allowing anyone to verify that the blockchain's accounting is correct. This is a design goal, not a claim that the current project can already provide it.

The public verification goal should eventually cover the protocol's accounting rules—for example, that transactions are valid, funds are not spent twice, and issuance, fees, and rewards follow the published rules—without revealing individual payment details. The exact properties and acceptable disclosures must be specified before choosing a protocol.

## Privacy boundary still to define

“Individual payment details” may include sender, recipient, amount, time, transaction existence, memo, and links between a creator and supporters. The project must decide which of these are hidden by default, what aggregate information is public, and whether a participant can selectively disclose information to an auditor or another party.

Privacy on the ledger does not automatically hide network metadata such as IP addresses or timing patterns, information exposed by a wallet or device, or details disclosed through exchanges and other services. User documentation must state these limitations plainly.

## Design constraints

- Do not assume pseudonymous public addresses provide payment privacy by themselves.
- Compare established confidential-transaction and zero-knowledge proof approaches; do not invent cryptographic primitives or select a scheme solely for marketing.
- Measure the effects of privacy proofs on transaction size, verification cost, fees, node requirements, wallet usability, and recovery.
- Ensure accounting proofs fail safely: invalid proofs or malformed transactions must never be accepted as valid state changes.
- Keep test data synthetic and testnet coins valueless. Never use real wallet secrets in examples or CI.

## Acceptance gates before mainnet

1. A precise threat model states what is protected, from whom, and what can still leak.
2. Independent reviewers can verify the required accounting invariants without being given individual payment details.
3. The implementation has adversarial, property, and regression tests for invalid proofs, double-spend attempts, and unauthorized issuance.
4. Qualified independent cryptographic reviewers have examined the proof system and its implementation, and critical findings are resolved.
5. Wallets and user documentation explain privacy limits, metadata risks, and any optional disclosure features.

Passing these gates reduces risk but cannot guarantee perfect privacy or security.
