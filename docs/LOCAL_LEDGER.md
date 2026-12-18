# Local ORBIT ledger quick start

> **Experimental, valueless development code.** This is a single-process local ledger, not a live cryptocurrency. It has no peer-to-peer network, BFT consensus, independent validators, privacy proofs, or production key management. All payment details are public in the local ledger. Do not use real funds, real user data, or market it as a usable mainnet.

## Install and test

Requires Python 3.11 or newer.

```sh
python -m venv .venv
. .venv/bin/activate
python -m pip install -e .
python -m unittest discover -s tests -v
```

On Windows PowerShell, activate with `.venv\\Scripts\\Activate.ps1`.

## Try it

```sh
orbit init --data orbit-devnet.json
orbit wallet create --out wallets/alice.wallet.json
orbit wallet create --out wallets/bob.wallet.json
```

Copy Alice and Bob's printed `dev1...` addresses. Fund Alice with valueless test units, send some to Bob, and inspect the ledger:

```sh
orbit faucet --data orbit-devnet.json --to ALICE_ADDRESS --amount 1000
orbit send --data orbit-devnet.json --wallet wallets/alice.wallet.json --to BOB_ADDRESS --amount 125
orbit balance --data orbit-devnet.json --address BOB_ADDRESS
orbit verify --data orbit-devnet.json
orbit history --data orbit-devnet.json
```

For creator reward distribution, create a JSON file such as `payouts.json`:

```json
[
  {"address": "BOB_ADDRESS", "amount": 125},
  {"address": "CAROL_ADDRESS", "amount": 75}
]
```

Then run:

```sh
orbit batch --data orbit-devnet.json --wallet wallets/alice.wallet.json --payouts payouts.json
```

## What this demonstrates

- Ed25519-signed transfers using the maintained `cryptography` library.
- Integer-only test-unit accounting, per-sender nonces, fee handling, and atomic multi-recipient payouts.
- A local hash-linked block file that can be replayed to check transaction signatures and accounting invariants.
- Tests for valid transfers, batch payouts, insufficient balances, persistence, network mismatch, and tampering.

## What it does not demonstrate

The local file has one writer; there is no distributed consensus or P2P replication. An operator can rewrite the entire file and recompute its hashes. The faucet can mint arbitrary test units. Fees are burned solely as a test behavior. Transaction amounts, senders, and recipients are public. Therefore this code does not satisfy ORBIT's privacy goal, does not implement the approved monetary policy, and is not safe for real value.
