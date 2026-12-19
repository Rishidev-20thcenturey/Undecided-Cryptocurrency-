from __future__ import annotations

import json
import multiprocessing
import tempfile
import unittest
from pathlib import Path
from typing import Any

from orbit.crypto import Wallet, generate_wallet, load_wallet, save_wallet
from orbit.ledger import Ledger, LedgerError, _block_hash


def _append_faucet_transactions(path: str, address: str, barrier: Any, count: int) -> None:
    ledger = Ledger.open(path)
    barrier.wait(timeout=15)
    for _ in range(count):
        ledger.faucet(address, 1)


def _append_transfers(
    path: str,
    wallet: Wallet,
    recipient: str,
    barrier: Any,
    count: int,
) -> None:
    ledger = Ledger.open(path)
    barrier.wait(timeout=15)
    for _ in range(count):
        ledger.transfer(wallet, [{"address": recipient, "amount": 1}], fee=1)


class LedgerTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        self.data_path = self.root / "ledger.json"
        self.ledger = Ledger.initialize(self.data_path)
        self.alice = generate_wallet()
        self.bob = generate_wallet()
        self.carol = generate_wallet()

    def tearDown(self) -> None:
        self.temp.cleanup()

    def test_faucet_transfer_and_fee_burn(self) -> None:
        self.ledger.faucet(self.alice.address, 100)
        txid = self.ledger.transfer(
            self.alice,
            [{"address": self.bob.address, "amount": 30}],
            fee=2,
        )
        self.assertEqual(len(txid), 64)
        self.assertEqual(self.ledger.balance(self.alice.address), 68)
        self.assertEqual(self.ledger.balance(self.bob.address), 30)
        self.assertEqual(self.ledger.total_supply, 98)
        self.assertEqual(self.ledger.verify()["height"], 2)

    def test_batch_payout_is_one_atomic_transfer(self) -> None:
        self.ledger.faucet(self.alice.address, 100)
        self.ledger.transfer(
            self.alice,
            [
                {"address": self.bob.address, "amount": 20},
                {"address": self.carol.address, "amount": 25},
            ],
            fee=1,
        )
        self.assertEqual(self.ledger.balance(self.alice.address), 54)
        self.assertEqual(self.ledger.balance(self.bob.address), 20)
        self.assertEqual(self.ledger.balance(self.carol.address), 25)
        self.assertEqual(self.ledger.total_supply, 99)
        self.assertEqual(len(self.ledger.history()), 2)

    def test_output_limit_stops_consuming_iterable_at_output_101(self) -> None:
        self.ledger.faucet(self.alice.address, 100)
        self.ledger.transfer(
            self.alice,
            ({"address": self.bob.address, "amount": 1} for _ in range(100)),
        )
        self.assertEqual(self.ledger.balance(self.alice.address), 0)
        self.assertEqual(self.ledger.balance(self.bob.address), 100)

        consumed: list[int] = []

        def excessive_outputs():
            for index in range(1_000_000):
                consumed.append(index)
                yield {"address": self.carol.address, "amount": 1}

        height = self.ledger.height
        with self.assertRaisesRegex(LedgerError, "between 1 and 100 outputs"):
            self.ledger.transfer(self.alice, excessive_outputs())
        self.assertEqual(len(consumed), 101)
        self.assertEqual(self.ledger.height, height)

    def test_concurrent_processes_do_not_overwrite_ledger_writes(self) -> None:
        process_count = 4
        writes_per_process = 4
        addresses = [generate_wallet().address for _ in range(process_count)]
        context = multiprocessing.get_context("spawn")
        barrier = context.Barrier(process_count)
        processes = [
            context.Process(
                target=_append_faucet_transactions,
                args=(str(self.data_path), address, barrier, writes_per_process),
            )
            for address in addresses
        ]

        try:
            for process in processes:
                process.start()
            for process in processes:
                process.join(timeout=30)
            alive = [process for process in processes if process.is_alive()]
            if alive:
                self.fail(f"{len(alive)} ledger writer process(es) did not finish")
            self.assertEqual([process.exitcode for process in processes], [0] * process_count)
        finally:
            for process in processes:
                if process.is_alive():
                    process.terminate()
                process.join(timeout=5)

        reopened = Ledger.open(self.data_path)
        self.assertEqual(reopened.height, process_count * writes_per_process)
        self.assertEqual(reopened.total_supply, process_count * writes_per_process)
        for address in addresses:
            self.assertEqual(reopened.balance(address), writes_per_process)

    def test_concurrent_processes_allocate_transfer_nonces_from_one_wallet(self) -> None:
        process_count = 4
        writes_per_process = 4
        transfer_count = process_count * writes_per_process
        fee_per_transfer = 1
        self.ledger.faucet(self.alice.address, 100)

        context = multiprocessing.get_context("spawn")
        barrier = context.Barrier(process_count)
        processes = [
            context.Process(
                target=_append_transfers,
                args=(str(self.data_path), self.alice, self.bob.address, barrier, writes_per_process),
            )
            for _ in range(process_count)
        ]

        try:
            for process in processes:
                process.start()
            for process in processes:
                process.join(timeout=30)
            alive = [process for process in processes if process.is_alive()]
            if alive:
                self.fail(f"{len(alive)} transfer writer process(es) did not finish")
            self.assertEqual([process.exitcode for process in processes], [0] * process_count)
        finally:
            for process in processes:
                if process.is_alive():
                    process.terminate()
                process.join(timeout=5)

        reopened = Ledger.open(self.data_path)
        transfers = [tx for tx in reopened.history() if tx.get("type") == "transfer"]
        self.assertEqual(len(transfers), transfer_count)
        self.assertEqual(
            sorted(tx["nonce"] for tx in transfers),
            list(range(transfer_count)),
        )
        self.assertTrue(all(tx["sender"] == self.alice.address for tx in transfers))
        self.assertEqual(reopened.balance(self.alice.address), 100 - transfer_count * (1 + fee_per_transfer))
        self.assertEqual(reopened.balance(self.bob.address), transfer_count)
        self.assertEqual(reopened.total_supply, 100 - transfer_count * fee_per_transfer)
        self.assertEqual(reopened.height, transfer_count + 1)
        self.assertEqual(reopened.verify()["transactions"], transfer_count + 1)

    def test_refresh_reloads_a_stale_ledger_snapshot(self) -> None:
        stale = Ledger.open(self.data_path)
        writer = Ledger.open(self.data_path)
        writer.faucet(self.alice.address, 7)

        self.assertEqual(stale.height, 0)
        self.assertEqual(stale.balance(self.alice.address), 0)
        self.assertEqual(stale.history(), [])

        self.assertIs(stale.refresh(), stale)
        self.assertEqual(stale.height, 1)
        self.assertEqual(stale.balance(self.alice.address), 7)
        self.assertEqual(stale.history()[0]["type"], "faucet")
        self.assertEqual(stale.verify()["supply"], 7)

    def test_insufficient_balance_does_not_append_block(self) -> None:
        self.ledger.faucet(self.alice.address, 10)
        height = self.ledger.height
        with self.assertRaisesRegex(LedgerError, "insufficient"):
            self.ledger.transfer(self.alice, [{"address": self.bob.address, "amount": 11}])
        self.assertEqual(self.ledger.height, height)
        self.assertEqual(self.ledger.balance(self.alice.address), 10)

    def test_persistence_and_wallet_permissions(self) -> None:
        wallet_path = self.root / "alice.wallet.json"
        save_wallet(self.alice, wallet_path)
        loaded = load_wallet(wallet_path)
        self.assertEqual(loaded.address, self.alice.address)
        self.ledger.faucet(loaded.address, 17)
        reopened = Ledger.open(self.data_path)
        self.assertEqual(reopened.balance(loaded.address), 17)

    def test_modified_transaction_is_rejected_even_if_block_hash_is_recomputed(self) -> None:
        self.ledger.faucet(self.alice.address, 50)
        self.ledger.transfer(self.alice, [{"address": self.bob.address, "amount": 10}])
        data = json.loads(self.data_path.read_text(encoding="utf-8"))
        tx = data["blocks"][2]["transactions"][0]
        tx["outputs"][0]["amount"] = 11
        data["blocks"][2]["hash"] = _block_hash(data["blocks"][2])
        self.data_path.write_text(json.dumps(data), encoding="utf-8")
        with self.assertRaisesRegex(LedgerError, "signature"):
            Ledger.open(self.data_path)

    def test_wrong_network_is_rejected(self) -> None:
        self.ledger.faucet(self.alice.address, 10)
        data = json.loads(self.data_path.read_text(encoding="utf-8"))
        data["blocks"][1]["transactions"][0]["network"] = "orbit-local-other"
        data["blocks"][1]["hash"] = _block_hash(data["blocks"][1])
        self.data_path.write_text(json.dumps(data), encoding="utf-8")
        with self.assertRaisesRegex(LedgerError, "another network"):
            Ledger.open(self.data_path)

    def test_genesis_only_local_chain_ids_are_allowed(self) -> None:
        with self.assertRaisesRegex(LedgerError, "orbit-local"):
            Ledger.initialize(self.root / "bad.json", "orbit-mainnet")

    def test_history_can_filter_sender_and_recipient(self) -> None:
        self.ledger.faucet(self.alice.address, 30)
        self.ledger.transfer(self.alice, [{"address": self.bob.address, "amount": 7}])
        self.assertEqual(len(self.ledger.history(self.alice.address)), 2)
        self.assertEqual(len(self.ledger.history(self.bob.address)), 1)
        self.assertEqual(self.ledger.history(self.bob.address)[0]["type"], "transfer")


if __name__ == "__main__":
    unittest.main()
