# Security policy

**Current scope:** experimental local-development software only. The repository contains a Python JSON-ledger demo and a separate Cosmos SDK/CometBFT application scaffold with a disposable, same-machine three-validator smoke test. There is no public or independently operated network, production wallet, mainnet, or real-value asset. Passing CI covers only the enumerated tests; it is not an independent security audit.

## Important limitations

- The Python faucet is unauthenticated. Anyone who can invoke the local CLI against the ledger can mint arbitrary valueless test units.
- Python ledger signatures authorize individual transfers, but the JSON file is operator-controlled. An operator can rewrite history and recompute its hash chain; hashes do not provide consensus or protect against a malicious file owner.
- Local OS file locking serializes cooperating writers on a supported local filesystem. It does not protect against manual edits, malicious processes, filesystem failures, or concurrent writers on filesystems that do not honor those locks.
- The Go smoke test runs three processes on one machine. It does not establish independent operation, production recovery, or network security.
- Payment details are public; there are no privacy proofs or production key-management guarantees. Do not use real funds, private user data, or production keys with either implementation.

## Reporting a vulnerability

Please do not post exploit details, private keys, seed phrases, or personal data in a public issue. If GitHub private vulnerability reporting is enabled for this repository, use it. Otherwise, contact the repository owner privately through GitHub and ask for a secure reporting channel before sharing sensitive details.

Do not test against systems you do not own or have explicit permission to test. There is no bug bounty program and no promise of compensation.

## Handling reports

A maintainer should acknowledge a private report, assess impact, coordinate a fix and disclosure timeline with the reporter, and publish a security advisory after users/operators can act. Do not publish a vulnerability or a claimed fix as resolved until it has been reviewed and tested.

Never send funds or secrets to the project as part of a report. No one from the project should ask for them.
