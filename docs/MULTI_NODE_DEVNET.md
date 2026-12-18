# Local multi-node Go devnet (engineering scaffold)

**Status:** experimental, disposable, and valueless. This is a local compatibility test for the Cosmos SDK/CometBFT candidate, not a public testnet or the final ORBIT application.

## Run it

The Go chain lives in [`../chain`](../chain/README.md). It requires Go `1.26.11`.

```sh
cd chain
go mod tidy
go test ./...
./scripts/devnet-smoke.sh
```

The smoke script builds `orbitd`, creates three temporary node homes and validator keys using the SDK test keyring, creates one shared genesis with `utest` balances, and starts three validator processes. It waits for each process to reach block height two or higher and see both peers. It then stops the processes and deletes the temporary data. The listeners are bound to `127.0.0.1`; the keys and balances are disposable.

If a local `orbitd` binary is already built, set `ORBITD=/path/to/orbitd` before running the script to skip its build step.

## What it demonstrates—and what it does not

It demonstrates that the current candidate SDK wiring can initialize a shared validator genesis and that three local CometBFT processes can connect and make progress together. It does not demonstrate independent validator operation, fault tolerance across machines, a production validator policy, user validation, or economic viability.

The application currently enables standard account, bank, proof-of-stake staking, slashing, evidence, consensus-parameter, and genesis utilities. It intentionally has no mint, reward/distribution, governance, production upgrade authority, batch-payout module, or privacy implementation. Payment details remain publicly visible through standard bank transactions. There is no faucet or real-value token.

## Safety and next gates

- Never reuse test keys or test balances; the test keyring stores development keys locally and the smoke script deletes its temporary directory at exit.
- Do not expose the generated node configurations to the public internet.
- A local three-process run does not count as independent operators.
- Before a durable public testnet or protocol freeze: finish the transaction and privacy specification, review the SDK/CometBFT release compatibility and threat model, obtain independent protocol/security review, then document validator operations and network-upgrade procedures.
- Mainnet, supply, issuance, rewards, genesis allocations, and any token value remain unapproved.
