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

The smoke test builds `orbitd`, creates three disposable validator homes and test keys under a temporary directory, initializes one shared genesis, and starts three local validator processes. It checks that each CometBFT RPC reports the expected local chain ID, waits for stable advancing consensus and both peers, queries committed bank state at a common height through all three REST APIs, then submits an offline-signed zero-fee ordinary bank transfer and verifies the committed sender/recipient balances. Historical responses must carry the requested height header. It then stops one equal-power validator, verifies the connected two-node remainder makes no commits without more than two-thirds voting power, restarts the stopped process from its existing database, and requires catch-up plus resumed commits. The application state uses Pebble so empty IAVL roots remain queryable. All listeners are bound to loopback; failures print node-log tails and cleanup terminates the processes and removes the temporary directory. This is an outage-style local P2P partition/quorum-loss/restart simulation, not a physical network-partition or independent-operator test.

The chain tests cover finite query-gas configuration, command-level zero rejection for the `start` flag and `app.toml`, a finite `start` value, and an unrelated command that must not be blocked by a zero query limit. Genesis tests reject malformed JSON and structurally valid but invalid bank/staking module state. Transaction tests cover ante-versus-message effects, insufficient fee balance, outputs-plus-fee insufficiency, and multi-message rollback. The signed validator key-rotation test checks its pending queue, fee burn, unchanged current key before the scheduled height, and activation at that height. Normal-height export is re-imported, and the 30-height committed-store test closes and reopens Pebble before rechecking current and historical queries. The committed-store Accounts test follows `NextKey` through every page, rejects duplicate expected or returned addresses, unpacks every returned account through the registered interface registry, and requires all 512 deterministic fixture addresses (plus the funded fixture account) without assuming response order or exact total count. It measures gas only after the full paginated response succeeds and requires at least 20x headroom using overflow-safe integer comparison. CI also runs module resolution, Go tests, static analysis, and the three-validator smoke test on changes under `chain/`. The current local cap is 4,000,000; the query test reports its aggregate fixture measurement in the workflow summary. This is a tested scaffold limit, not a public RPC deployment value: before serving untrusted clients, operators must repeat the query/resource acceptance test for the expected chain state, enabled APIs, and node budget. Passing CI verifies only this disposable local profile; it is not a public testnet or independent-operator test.

## Deliberate limits

- The only account/transfer/consensus functionality comes from standard SDK `auth`, `bank`, `staking`, `slashing`, `evidence`, `consensus`, and `genutil` modules.
- The development bond denomination is `utest`; genesis balances and validator keys are disposable and have no value.
- `orbitd start` refuses `query-gas-limit = 0`; the SDK's zero default is unbounded. The finite local default is only a tested scaffold setting, not a public RPC resource budget.
- The standard SDK ante handler currently routes any nonzero ordinary transaction fee to `fee_collector`. D-05 remains open; this implementation default is not an approved fee policy, and the local smoke transaction uses zero fees. No distribution/reward module is enabled, and no ordinary fee burn or validator reward is promised.
- The app deliberately omits minting, distribution/rewards, governance, a custom batch-payout module, privacy proofs, and production upgrade governance.
- Local nodes on one machine are a software smoke test, not independent operators or a security review.
- Do not expose these default development configurations to the public internet or use real keys, funds, or user data.

The Python package in `../orbit/` remains a separate product-flow demo. Neither implementation is ready for real payments.
