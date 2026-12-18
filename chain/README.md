# ORBIT Go development-chain scaffold

This directory contains an early Cosmos SDK application scaffold for compatibility and local multi-node testing. It is not the production ORBIT protocol, a public testnet, or an independently operated network.

## Requirements

- Go `1.26.11`, as declared by the candidate Cosmos SDK `v0.55.2` release.
- No Docker is required for the local smoke test.

## Verify the scaffold

From this directory:

```sh
go mod tidy
go test ./...
go vet ./...
./scripts/devnet-smoke.sh
```

The smoke test builds `orbitd`, creates three disposable validator homes and test keys under a temporary directory, initializes one shared genesis, and starts three local validator processes. It waits for stable, advancing consensus and both peers, queries committed bank state at a common height through all three REST APIs, then submits an offline-signed ordinary bank transfer and verifies the committed sender/recipient balances. The application state uses Pebble so empty IAVL roots remain queryable. All listeners are bound to loopback; this remains a local, valueless smoke test.

The CI workflow runs formatting, module resolution, Go tests, static analysis, and the three-validator smoke test on changes under `chain/`. Passing CI verifies this disposable local profile only; it is not a public testnet or independent-operator test.

## Deliberate limits

- The only account/transfer/consensus functionality comes from standard SDK `auth`, `bank`, `staking`, `slashing`, `evidence`, `consensus`, and `genutil` modules.
- The development bond denomination is `utest`; genesis balances and validator keys are disposable and have no value.
- The app deliberately omits minting, distribution/rewards, governance, a custom batch-payout module, privacy proofs, and production upgrade governance.
- Local nodes on one machine are a software smoke test, not independent operators or a security review.
- Do not expose these default development configurations to the public internet or use real keys, funds, or user data.

The Python package in `../orbit/` remains a separate product-flow demo. Neither implementation is ready for real payments.
