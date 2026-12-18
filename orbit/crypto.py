"""Wallet helpers for the local devnet.

Ed25519 comes from the maintained `cryptography` package. Wallet files are
plain test keys, not encrypted keystores; use only valueless local data.
"""

from __future__ import annotations

import hashlib
import json
import os
import stat
from dataclasses import dataclass, field
from pathlib import Path

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import (
    Ed25519PrivateKey,
    Ed25519PublicKey,
)


@dataclass(frozen=True, repr=False)
class Wallet:
    private_key: bytes = field(repr=False)
    public_key: bytes

    @property
    def address(self) -> str:
        return address_from_public_key(self.public_key)


def address_from_public_key(public_key: bytes) -> str:
    if len(public_key) != 32:
        raise ValueError("Ed25519 public key must be 32 bytes")
    digest = hashlib.sha256(b"orbit-local-address-v1:" + public_key).hexdigest()
    return "dev1" + digest[:40]


def is_valid_address(address: str) -> bool:
    return (
        isinstance(address, str)
        and len(address) == 44
        and address.startswith("dev1")
        and all(char in "0123456789abcdef" for char in address[4:])
    )


def generate_wallet() -> Wallet:
    private_key = Ed25519PrivateKey.generate()
    raw_private = private_key.private_bytes(
        encoding=serialization.Encoding.Raw,
        format=serialization.PrivateFormat.Raw,
        encryption_algorithm=serialization.NoEncryption(),
    )
    raw_public = private_key.public_key().public_bytes(
        encoding=serialization.Encoding.Raw,
        format=serialization.PublicFormat.Raw,
    )
    return Wallet(private_key=raw_private, public_key=raw_public)


def save_wallet(wallet: Wallet, path: str | Path) -> Path:
    target = Path(path)
    target.parent.mkdir(parents=True, exist_ok=True)
    record = {
        "format": "orbit-local-wallet-v1",
        "public_key": wallet.public_key.hex(),
        "private_key": wallet.private_key.hex(),
        "address": wallet.address,
        "warning": "UNENCRYPTED LOCAL TEST KEY; NEVER USE FOR REAL FUNDS",
    }
    payload = json.dumps(record, sort_keys=True, indent=2) + "\n"
    flags = os.O_WRONLY | os.O_CREAT | os.O_EXCL
    if hasattr(os, "O_BINARY"):
        flags |= os.O_BINARY
    fd = os.open(target, flags, 0o600)
    with os.fdopen(fd, "w", encoding="utf-8") as stream:
        stream.write(payload)
        stream.flush()
        os.fsync(stream.fileno())
    return target


def load_wallet(path: str | Path) -> Wallet:
    source = Path(path)
    if os.name == "posix":
        mode = stat.S_IMODE(source.stat().st_mode)
        if mode & 0o077:
            raise ValueError("wallet file permissions are too open; chmod it to 600")
    try:
        record = json.loads(source.read_text(encoding="utf-8"))
        if not isinstance(record, dict):
            raise ValueError("wallet file must contain a JSON object")
        if record.get("format") != "orbit-local-wallet-v1":
            raise ValueError("unsupported wallet file format")
        private_key = bytes.fromhex(record["private_key"])
        public_key = bytes.fromhex(record["public_key"])
    except (KeyError, TypeError, json.JSONDecodeError) as exc:
        raise ValueError("invalid wallet file") from exc
    if len(private_key) != 32 or len(public_key) != 32:
        raise ValueError("wallet key has an invalid length")
    derived_public = Ed25519PrivateKey.from_private_bytes(private_key).public_key().public_bytes(
        encoding=serialization.Encoding.Raw,
        format=serialization.PublicFormat.Raw,
    )
    if derived_public != public_key or record.get("address") != address_from_public_key(public_key):
        raise ValueError("wallet key/address mismatch")
    return Wallet(private_key=private_key, public_key=public_key)


def sign_message(private_key: bytes, message: bytes) -> bytes:
    if len(private_key) != 32:
        raise ValueError("Ed25519 private key must be 32 bytes")
    return Ed25519PrivateKey.from_private_bytes(private_key).sign(message)


def verify_signature(public_key: bytes, signature: bytes, message: bytes) -> bool:
    try:
        Ed25519PublicKey.from_public_bytes(public_key).verify(signature, message)
    except (InvalidSignature, ValueError):
        return False
    return True
