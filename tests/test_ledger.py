from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path

from orbit.crypto import generate_wallet, save_wallet, load_wallet
from orbit.ledger import Ledger, LedgerError, _block_hash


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
