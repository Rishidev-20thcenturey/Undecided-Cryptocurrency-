"""Local-only JSON ledger used to exercise ORBIT payment flows.

Concurrent local writers are serialized with a sidecar file lock. This is not a
distributed blockchain: there is no P2P network or consensus, and an operator
can still rewrite the whole file and recompute its hashes.
"""

from __future__ import annotations

from contextlib import contextmanager
import copy
import hashlib
import json
import os
import tempfile
import time
from pathlib import Path
from typing import Iterable, Iterator, Mapping

import portalocker

from .crypto import Wallet, address_from_public_key, is_valid_address, sign_message, verify_signature

MAX_ATOMIC = 2**63 - 1
GENESIS_PREVIOUS_HASH = "0" * 64
LOCAL_CHAIN_ID = "orbit-local-1"


class LedgerError(ValueError):
    """A local-ledger operation or validation failed."""


@contextmanager
def _ledger_lock(path: Path) -> Iterator[None]:
    """Lock a stable sidecar file so atomic replacement cannot split writers."""
    lock_path = path.with_name(f"{path.name}.lock")
    try:
        with portalocker.Lock(str(lock_path), mode="a"):
            yield
    except portalocker.exceptions.LockException as exc:
        raise LedgerError(f"could not lock local ledger {path}: {exc}") from exc


def _canonical_json(value: object) -> bytes:
    return json.dumps(
        value,
        ensure_ascii=True,
        sort_keys=True,
        separators=(",", ":"),
        allow_nan=False,
    ).encode("utf-8")


def _block_hash(block: Mapping[str, object]) -> str:
    header = {
        "height": block["height"],
        "timestamp": block["timestamp"],
        "previous_hash": block["previous_hash"],
        "transactions": block["transactions"],
    }
    return hashlib.sha256(_canonical_json(header)).hexdigest()


def _positive_int(value: object, label: str, *, allow_zero: bool = False) -> int:
    if isinstance(value, bool) or not isinstance(value, int):
        raise LedgerError(f"{label} must be an integer")
    minimum = 0 if allow_zero else 1
    if value < minimum or value > MAX_ATOMIC:
        raise LedgerError(f"{label} must be between {minimum} and {MAX_ATOMIC}")
    return value


def _address(value: object, label: str) -> str:
    if not isinstance(value, str) or not is_valid_address(value):
        raise LedgerError(f"{label} is not a valid local devnet address")
    return value


class Ledger:
    """A local JSON-ledger snapshot with advisory locking for local writers.

    ``open`` reads a point-in-time snapshot. Read methods continue to use that
    snapshot until :meth:`refresh` is called; faucet and transfer writes always
    refresh under the process lock before calculating and applying a mutation.
    """

    def __init__(self, path: str | Path, data: dict[str, object]):
        self.path = Path(path)
        self.data = data
        self._state_from_chain()  # Refuse to open corrupt or unsupported state.

    @classmethod
    def initialize(cls, path: str | Path, chain_id: str = LOCAL_CHAIN_ID) -> "Ledger":
        target = Path(path)
        target.parent.mkdir(parents=True, exist_ok=True)
        with _ledger_lock(target):
            if target.exists():
                raise LedgerError(f"ledger already exists: {target}")
            if not isinstance(chain_id, str) or not chain_id.startswith("orbit-local-"):
                raise LedgerError("only orbit-local-* chains are supported by this dev-only program")
            genesis = {
                "height": 0,
                "timestamp": 0,
                "previous_hash": GENESIS_PREVIOUS_HASH,
                "transactions": [],
            }
            genesis["hash"] = _block_hash(genesis)
            ledger = cls(
                target,
                {
                    "schema_version": 1,
                    "network": chain_id,
                    "dev_mode": True,
                    "blocks": [genesis],
                },
            )
            ledger._save()
            return ledger

    @staticmethod
    def _read_data(source: Path) -> dict[str, object]:
        try:
            data = json.loads(source.read_text(encoding="utf-8"))
        except FileNotFoundError:
            raise LedgerError(f"ledger not found: {source}; run `orbit init` first") from None
        except json.JSONDecodeError as exc:
            raise LedgerError(f"ledger file is not valid JSON: {source}") from exc
        if not isinstance(data, dict):
            raise LedgerError("ledger root must be an object")
        return data

    @classmethod
    def open(cls, path: str | Path) -> "Ledger":
        source = Path(path)
        return cls(source, cls._read_data(source))

    def _refresh_from_disk(self) -> None:
        """Reload validated state; callers must hold the sidecar process lock."""
        fresh = type(self).open(self.path)
        self.data = fresh.data

    def refresh(self) -> "Ledger":
        """Reload this instance's point-in-time snapshot under the writer lock."""
        with _ledger_lock(self.path):
            self._refresh_from_disk()
        return self

    @property
    def network(self) -> str:
        return str(self.data["network"])

    @property
    def height(self) -> int:
        return len(self.data["blocks"]) - 1  # type: ignore[arg-type]

    def _state_from_chain(self) -> dict[str, object]:
        if self.data.get("schema_version") != 1:
            raise LedgerError("unsupported ledger schema version")
        network = self.data.get("network")
        if not isinstance(network, str) or not network.startswith("orbit-local-"):
            raise LedgerError("this program only opens orbit-local-* devnets")
        if self.data.get("dev_mode") is not True:
            raise LedgerError("refusing non-dev ledger; this program is not a mainnet client")
        blocks = self.data.get("blocks")
        if not isinstance(blocks, list) or not blocks:
            raise LedgerError("ledger must contain a genesis block")

        balances: dict[str, int] = {}
        nonces: dict[str, int] = {}
        supply = 0
        previous_hash = GENESIS_PREVIOUS_HASH
        previous_time = 0
        for index, block in enumerate(blocks):
            if not isinstance(block, dict):
                raise LedgerError(f"block {index} is not an object")
            if set(block) != {"height", "timestamp", "previous_hash", "transactions", "hash"}:
                raise LedgerError(f"block {index} has missing or unexpected fields")
            height = block.get("height")
            timestamp = block.get("timestamp")
            txs = block.get("transactions")
            if isinstance(height, bool) or not isinstance(height, int) or height != index:
                raise LedgerError(f"invalid block height at index {index}")
            if isinstance(timestamp, bool) or not isinstance(timestamp, int) or timestamp < previous_time:
                raise LedgerError(f"invalid block timestamp at height {index}")
            if block.get("previous_hash") != previous_hash:
                raise LedgerError(f"broken previous-hash link at height {index}")
            if not isinstance(txs, list):
                raise LedgerError(f"transactions must be a list at height {index}")
            if block.get("hash") != _block_hash(block):
                raise LedgerError(f"block hash mismatch at height {index}")
            if index == 0:
                if timestamp != 0 or txs:
                    raise LedgerError("genesis block must have timestamp 0 and no transactions")
            else:
                for tx in txs:
                    if not isinstance(tx, dict):
                        raise LedgerError(f"invalid transaction in block {index}")
                    balances, nonces, supply = self._apply_transaction(
                        tx, balances, nonces, supply
                    )
            previous_hash = str(block["hash"])
            previous_time = timestamp
        if sum(balances.values()) != supply:
            raise LedgerError("ledger accounting invariant failed: balances do not equal supply")
        return {"balances": balances, "nonces": nonces, "supply": supply}

    def _apply_transaction(
        self,
        tx: dict[str, object],
        balances: dict[str, int],
        nonces: dict[str, int],
        supply: int,
    ) -> tuple[dict[str, int], dict[str, int], int]:
        kind = tx.get("type")
        if kind == "faucet":
            if set(tx) != {"type", "network", "recipient", "amount"}:
                raise LedgerError("faucet transaction has unexpected fields")
            if tx.get("network") != self.network:
                raise LedgerError("faucet transaction is for another network")
            recipient = _address(tx.get("recipient"), "recipient")
            amount = _positive_int(tx.get("amount"), "amount")
            if supply + amount > MAX_ATOMIC:
                raise LedgerError("local devnet supply limit exceeded")
            balances[recipient] = balances.get(recipient, 0) + amount
            supply += amount
            return balances, nonces, supply

        if kind != "transfer":
            raise LedgerError(f"unknown transaction type: {kind!r}")
        required = {
            "type", "network", "sender", "public_key", "nonce", "outputs", "fee", "signature"
        }
        if set(tx) != required:
            raise LedgerError("transfer transaction fields do not match the local protocol")
        if tx.get("network") != self.network:
            raise LedgerError("transaction is for another network")
        sender = _address(tx.get("sender"), "sender")
        public_hex = tx.get("public_key")
        signature_hex = tx.get("signature")
        if not isinstance(public_hex, str) or not isinstance(signature_hex, str):
            raise LedgerError("transaction public key/signature must be hex strings")
        try:
            public_key = bytes.fromhex(public_hex)
            signature = bytes.fromhex(signature_hex)
        except ValueError as exc:
            raise LedgerError("transaction public key/signature is malformed") from exc
        if len(public_key) != 32 or address_from_public_key(public_key) != sender:
            raise LedgerError("sender does not match transaction public key")
        nonce = _positive_int(tx.get("nonce"), "nonce", allow_zero=True)
        expected_nonce = nonces.get(sender, 0)
        if nonce != expected_nonce:
            raise LedgerError(f"invalid nonce for sender; expected {expected_nonce}")
        outputs = tx.get("outputs")
        if not isinstance(outputs, list) or not outputs or len(outputs) > 100:
            raise LedgerError("transfer must have between 1 and 100 outputs")
        normalized_outputs: list[dict[str, object]] = []
        total_outputs = 0
        for output in outputs:
            if not isinstance(output, dict) or set(output) != {"address", "amount"}:
                raise LedgerError("each output must contain only address and amount")
            recipient = _address(output.get("address"), "output address")
            amount = _positive_int(output.get("amount"), "output amount")
            total_outputs += amount
            if total_outputs > MAX_ATOMIC:
                raise LedgerError("total output amount exceeds local devnet limit")
            normalized_outputs.append({"address": recipient, "amount": amount})
        fee = _positive_int(tx.get("fee"), "fee", allow_zero=True)
        if total_outputs + fee > MAX_ATOMIC:
            raise LedgerError("outputs plus fee exceed local devnet limit")
        unsigned = {
            "type": "transfer",
            "network": self.network,
            "sender": sender,
            "public_key": public_hex,
            "nonce": nonce,
            "outputs": normalized_outputs,
            "fee": fee,
        }
        message = _canonical_json(unsigned)
        if not verify_signature(public_key, signature, message):
            raise LedgerError("invalid transaction signature")
        cost = total_outputs + fee
        if balances.get(sender, 0) < cost:
            raise LedgerError("insufficient test-unit balance")
        balances[sender] = balances.get(sender, 0) - cost
        for output in normalized_outputs:
            recipient = str(output["address"])
            balances[recipient] = balances.get(recipient, 0) + int(output["amount"])
        nonces[sender] = expected_nonce + 1
        supply -= fee  # Prototype policy: fees are burned; this is not an economic decision.
        return balances, nonces, supply

    def _append_transaction(self, transaction: dict[str, object]) -> None:
        old_data = self.data
        new_data = copy.deepcopy(self.data)
        blocks = new_data["blocks"]
        assert isinstance(blocks, list)
        previous = blocks[-1]
        previous_hash = str(previous["hash"])
        timestamp = max(int(time.time()), int(previous["timestamp"]))
        block: dict[str, object] = {
            "height": len(blocks),
            "timestamp": timestamp,
            "previous_hash": previous_hash,
            "transactions": [transaction],
        }
        block["hash"] = _block_hash(block)
        blocks.append(block)
        self.data = new_data
        try:
            self._state_from_chain()
            self._save()
        except Exception:
            self.data = old_data
            raise

    def _save(self) -> None:
        self.path.parent.mkdir(parents=True, exist_ok=True)
        fd, temp_name = tempfile.mkstemp(prefix=self.path.name + ".", suffix=".tmp", dir=self.path.parent)
        try:
            if os.name == "posix":
                os.fchmod(fd, 0o600)
            with os.fdopen(fd, "w", encoding="utf-8") as stream:
                json.dump(self.data, stream, sort_keys=True, indent=2)
                stream.write("\n")
                stream.flush()
                os.fsync(stream.fileno())
            os.replace(temp_name, self.path)
        finally:
            if os.path.exists(temp_name):
                os.unlink(temp_name)

    def faucet(self, recipient: str, amount: int) -> None:
        recipient = _address(recipient, "recipient")
        amount = _positive_int(amount, "amount")
        with _ledger_lock(self.path):
            self._refresh_from_disk()
            self._append_transaction(
                {"type": "faucet", "network": self.network, "recipient": recipient, "amount": amount}
            )

    def transfer(self, wallet: Wallet, outputs: Iterable[Mapping[str, object]], fee: int = 0) -> str:
        if not isinstance(wallet, Wallet):
            raise LedgerError("a local test wallet is required")
        normalized_outputs: list[dict[str, object]] = []
        for output in outputs:
            if len(normalized_outputs) == 100:
                raise LedgerError("transfer must have between 1 and 100 outputs")
            if not isinstance(output, Mapping):
                raise LedgerError("each payout must be a mapping")
            if set(output) != {"address", "amount"}:
                raise LedgerError("each payout must contain only address and amount")
            normalized_outputs.append(
                {
                    "address": _address(output["address"], "output address"),
                    "amount": _positive_int(output["amount"], "output amount"),
                }
            )
        if not normalized_outputs:
            raise LedgerError("transfer must have between 1 and 100 outputs")
        fee = _positive_int(fee, "fee", allow_zero=True)
        with _ledger_lock(self.path):
            self._refresh_from_disk()
            state = self._state_from_chain()
            sender = wallet.address
            unsigned: dict[str, object] = {
                "type": "transfer",
                "network": self.network,
                "sender": sender,
                "public_key": wallet.public_key.hex(),
                "nonce": state["nonces"].get(sender, 0),  # type: ignore[union-attr]
                "outputs": normalized_outputs,
                "fee": fee,
            }
            signature = sign_message(wallet.private_key, _canonical_json(unsigned)).hex()
            transaction = {**unsigned, "signature": signature}
            txid = hashlib.sha256(_canonical_json(transaction)).hexdigest()
            self._append_transaction(transaction)
            return txid

    def balance(self, address: str) -> int:
        address = _address(address, "address")
        state = self._state_from_chain()
        return state["balances"].get(address, 0)  # type: ignore[union-attr]

    @property
    def total_supply(self) -> int:
        return int(self._state_from_chain()["supply"])

    def history(self, address: str | None = None) -> list[dict[str, object]]:
        if address is not None:
            address = _address(address, "address")
        blocks = self.data["blocks"]
        assert isinstance(blocks, list)
        result: list[dict[str, object]] = []
        for block in blocks[1:]:
            for tx in block["transactions"]:
                if address is None or self._transaction_involves(tx, address):
                    result.append(copy.deepcopy(tx))
        return result

    @staticmethod
    def _transaction_involves(tx: dict[str, object], address: str) -> bool:
        if tx.get("type") == "faucet":
            return tx.get("recipient") == address
        if tx.get("sender") == address:
            return True
        outputs = tx.get("outputs", [])
        return isinstance(outputs, list) and any(
            isinstance(output, dict) and output.get("address") == address for output in outputs
        )

    def verify(self) -> dict[str, int]:
        state = self._state_from_chain()
        return {
            "height": self.height,
            "blocks": self.height + 1,
            "transactions": len(self.history()),
            "supply": int(state["supply"]),
        }
