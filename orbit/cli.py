"""Command line interface for the local-only ORBIT development ledger."""

from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

from .crypto import generate_wallet, load_wallet, save_wallet
from .ledger import LOCAL_CHAIN_ID, Ledger, LedgerError


def _parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="orbit",
        description="ORBIT local devnet (test units only; not a live cryptocurrency)",
    )
    sub = parser.add_subparsers(dest="command", required=True)

    init = sub.add_parser("init", help="create a new local-only ledger")
    init.add_argument("--data", default="orbit-devnet.json", help="ledger file path")
    init.add_argument("--chain-id", default=LOCAL_CHAIN_ID, help="must start with orbit-local-")

    wallet = sub.add_parser("wallet", help="create or inspect a local test wallet")
    wallet_sub = wallet.add_subparsers(dest="wallet_command", required=True)
    wallet_create = wallet_sub.add_parser("create", help="create an unencrypted local test key")
    wallet_create.add_argument("--out", required=True, help="wallet file path (must not already exist)")
    wallet_address = wallet_sub.add_parser("address", help="show a wallet's devnet address")
    wallet_address.add_argument("--wallet", required=True)

    faucet = sub.add_parser(
        "faucet",
        help="mint valueless test units via the unauthenticated local demo faucet",
    )
    faucet.add_argument("--data", default="orbit-devnet.json")
    faucet.add_argument("--to", required=True, dest="recipient")
    faucet.add_argument("--amount", required=True, type=int)

    balance = sub.add_parser("balance", help="show a local test-unit balance")
    balance.add_argument("--data", default="orbit-devnet.json")
    balance.add_argument("--address", required=True)

    send = sub.add_parser("send", help="send test units to one recipient")
    send.add_argument("--data", default="orbit-devnet.json")
    send.add_argument("--wallet", required=True)
    send.add_argument("--to", required=True, dest="recipient")
    send.add_argument("--amount", required=True, type=int)
    send.add_argument("--fee", default=0, type=int, help="fee is burned in this prototype")

    batch = sub.add_parser("batch", help="send test-unit rewards to several recipients")
    batch.add_argument("--data", default="orbit-devnet.json")
    batch.add_argument("--wallet", required=True)
    batch.add_argument("--payouts", required=True, help="JSON file: [{\"address\":...,\"amount\":...}]")
    batch.add_argument("--fee", default=0, type=int)

    history = sub.add_parser("history", help="show public local-ledger transactions")
    history.add_argument("--data", default="orbit-devnet.json")
    history.add_argument("--address", help="filter by address")

    verify = sub.add_parser("verify", help="replay and validate the local hash chain")
    verify.add_argument("--data", default="orbit-devnet.json")

    info = sub.add_parser("info", help="show local chain status")
    info.add_argument("--data", default="orbit-devnet.json")

    return parser


def main(argv: list[str] | None = None) -> int:
    parser = _parser()
    args = parser.parse_args(argv)
    try:
        if args.command == "init":
            ledger = Ledger.initialize(args.data, args.chain_id)
            print(f"Initialized {ledger.network} at {Path(args.data)}")
            print("LOCAL DEVNET ONLY — no consensus, P2P, privacy, or real value.")
            return 0
        if args.command == "wallet":
            if args.wallet_command == "create":
                wallet = generate_wallet()
                path = save_wallet(wallet, args.out)
                print(f"address: {wallet.address}")
                print(f"wallet file: {path}")
                print("Keep this unencrypted test key out of Git; never use it for real funds.")
                return 0
            wallet = load_wallet(args.wallet)
            print(wallet.address)
            return 0
        if args.command == "faucet":
            ledger = Ledger.open(args.data)
            ledger.faucet(args.recipient, args.amount)
            print(f"Minted {args.amount} valueless test units to {args.recipient}")
            return 0
        if args.command == "balance":
            ledger = Ledger.open(args.data)
            print(ledger.balance(args.address))
            return 0
        if args.command == "send":
            ledger = Ledger.open(args.data)
            wallet = load_wallet(args.wallet)
            txid = ledger.transfer(wallet, [{"address": args.recipient, "amount": args.amount}], args.fee)
            print(f"transaction: {txid}")
            print(f"new block height: {ledger.height}")
            return 0
        if args.command == "batch":
            ledger = Ledger.open(args.data)
            wallet = load_wallet(args.wallet)
            payouts = json.loads(Path(args.payouts).read_text(encoding="utf-8"))
            if not isinstance(payouts, list):
                raise LedgerError("payouts file must contain a JSON list")
            txid = ledger.transfer(wallet, payouts, args.fee)
            print(f"transaction: {txid}")
            print(f"recipients: {len(payouts)}")
            print(f"new block height: {ledger.height}")
            return 0
        if args.command == "history":
            ledger = Ledger.open(args.data)
            print(json.dumps(ledger.history(args.address), indent=2, sort_keys=True))
            return 0
        if args.command == "verify":
            ledger = Ledger.open(args.data)
            print(json.dumps(ledger.verify(), indent=2, sort_keys=True))
            print("Local consistency check only; this does not establish distributed consensus.")
            return 0
        if args.command == "info":
            ledger = Ledger.open(args.data)
            print(json.dumps({"network": ledger.network, **ledger.verify()}, indent=2, sort_keys=True))
            print("LOCAL DEVNET ONLY — transaction details are public and the file can be rewritten by its operator.")
            return 0
        parser.error("unknown command")
    except (OSError, ValueError, json.JSONDecodeError) as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 2
    return 0
