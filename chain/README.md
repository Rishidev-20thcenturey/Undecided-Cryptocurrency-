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

The smoke test builds `orbitd`, creates three disposable validator homes and test keys under a temporary directory, initializes one shared genesis, then starts three local validator processes. It waits until all three have produced blocks and each sees both peers, then stops the nodes and removes the temporary homes. All listeners are bound to loopback.

The CI workflow runs these checks on changes under `chain/`. The current Agent Mode workspace does not have Go installed, so the first real compile and devnet result must come from that workflow.

## Deliberate limits

- The only account/transfer/consensus functionality comes from standard SDK `auth`, `bank`, `staking`, `slashing`, `evidence`, `consensus`, and `genutil` modules.
- The development bond denomination is `utest`; genesis balances and validator keys are disposable and have no value.
- The app deliberately omits minting, distribution/rewards, governance, a custom batch-payout module, privacy proofs, and production upgrade governance.
- Local nodes on one machine are a software smoke test, not independent operators or a security review.
- Do not expose these default development configurations to the public internet or use real keys, funds, or user data.

The Python package in `../orbit/` remains a separate product-flow demo. Neither implementation is ready for real payments.
