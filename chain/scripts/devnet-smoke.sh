#!/usr/bin/env bash
set -Eeuo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
CHAIN_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/orbit-devnet-smoke.XXXXXX")"
CHAIN_ID="orbit-devnet-local-1"
GENESIS_COINS="1000000000utest"
SELF_BOND="100000000utest"
PIDS=()

cleanup() {
  status=$?
  trap - EXIT
  for pid in "${PIDS[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  for pid in "${PIDS[@]:-}"; do
    wait "$pid" 2>/dev/null || true
  done
  if (( status != 0 )); then
    echo "Local devnet failed; node logs follow:" >&2
    for log_file in "$TMP_DIR"/node-*.log; do
      [[ -f "$log_file" ]] || continue
      echo "--- $log_file (tail) ---" >&2
      tail -n 100 "$log_file" >&2 || true
    done
  fi
  rm -rf "$TMP_DIR"
  exit "$status"
}
trap cleanup EXIT INT TERM

cd "$CHAIN_DIR"
BIN="${ORBITD:-}"
if [[ -z "$BIN" ]]; then
  BIN="$TMP_DIR/orbitd"
  go build -o "$BIN" ./cmd/orbitd
fi

HOMES=()
KEYS=(validator0 validator1 validator2)
ADDRS=()
for i in 0 1 2; do
  home="$TMP_DIR/node-$i"
  HOMES+=("$home")
  "$BIN" init "local-validator-$i" --chain-id "$CHAIN_ID" --home "$home" >/dev/null
  "$BIN" keys add "${KEYS[$i]}" --keyring-backend test --home "$home" >/dev/null 2>&1
  ADDRS+=("$("$BIN" keys show "${KEYS[$i]}" -a --keyring-backend test --home "$home")")
done

# Build one shared genesis with three disposable local validator accounts.
for addr in "${ADDRS[@]}"; do
  "$BIN" genesis add-genesis-account "$addr" "$GENESIS_COINS" \
    --keyring-backend test --home "${HOMES[0]}" >/dev/null
done
for i in 1 2; do
  cp "${HOMES[0]}/config/genesis.json" "${HOMES[$i]}/config/genesis.json"
done

GENTX_DIR="$TMP_DIR/gentxs"
mkdir -p "$GENTX_DIR"
for i in 0 1 2; do
  home="${HOMES[$i]}"
  "$BIN" genesis gentx "${KEYS[$i]}" "$SELF_BOND" \
    --chain-id "$CHAIN_ID" --keyring-backend test --home "$home" >/dev/null
  shopt -s nullglob
  gentxs=("$home"/config/gentx/*.json)
  shopt -u nullglob
  if (( ${#gentxs[@]} != 1 )); then
    echo "expected one gentx for validator $i; found ${#gentxs[@]}" >&2
    exit 1
  fi
  cp "${gentxs[0]}" "$GENTX_DIR/validator-$i.json"
done

"$BIN" genesis collect-gentxs --gentx-dir "$GENTX_DIR" --home "${HOMES[0]}" >/dev/null
for i in 1 2; do
  cp "${HOMES[0]}/config/genesis.json" "${HOMES[$i]}/config/genesis.json"
done

NODE_IDS=()
for home in "${HOMES[@]}"; do
  NODE_IDS+=("$("$BIN" comet show-node-id --home "$home")")
done

# Keep every listener loopback-only and give each local process unique ports.
python3 - "$TMP_DIR" "${NODE_IDS[@]}" <<'PY'
from pathlib import Path
import json
import sys

root = Path(sys.argv[1])
node_ids = sys.argv[2:]


def update_toml(path: Path, changes: dict[str, dict[str, object]]) -> None:
    lines = path.read_text().splitlines()
    section = ""
    found = {(section_name, key): False for section_name, values in changes.items() for key in values}
    output = []
    for line in lines:
        stripped = line.strip()
        if stripped.startswith("[") and stripped.endswith("]"):
            section = stripped[1:-1]
        key = stripped.split("=", 1)[0].strip() if "=" in stripped else ""
        token = (section, key)
        if token in found:
            value = changes[section][key]
            rendered = ("true" if value else "false") if isinstance(value, bool) else json.dumps(value)
            output.append(f"{key} = {rendered}")
            found[token] = True
        else:
            output.append(line)
    missing = [f"{section}.{key}" for (section, key), present in found.items() if not present]
    if missing:
        raise SystemExit(f"missing expected config keys in {path}: {', '.join(missing)}")
    path.write_text("\n".join(output) + "\n")

for index, node_id in enumerate(node_ids):
    peers = [
        f"{other_id}@127.0.0.1:{26656 + other_index * 100}"
        for other_index, other_id in enumerate(node_ids)
        if other_index != index
    ]
    config_path = root / f"node-{index}" / "config" / "config.toml"
    app_path = root / f"node-{index}" / "config" / "app.toml"
    update_toml(
        config_path,
        {
            "": {"proxy_app": f"tcp://127.0.0.1:{26658 + index * 100}"},
            "rpc": {
                "laddr": f"tcp://127.0.0.1:{26657 + index * 100}",
                "pprof_laddr": "",
            },
            "p2p": {
                "laddr": f"tcp://127.0.0.1:{26656 + index * 100}",
                "persistent_peers": ",".join(peers),
                "addr_book_strict": False,
                "allow_duplicate_ip": True,
            },
        },
    )
    update_toml(
        app_path,
        {
            "": {"minimum-gas-prices": "0utest"},
            "api": {
                "enable": True,
                "address": f"tcp://127.0.0.1:{1317 + index * 10}",
            },
            "grpc": {"address": f"127.0.0.1:{9090 + index * 10}"},
        },
    )
PY

RPC_PORTS=()
for i in 0 1 2; do
  rpc_port=$((26657 + i * 100))
  RPC_PORTS+=("$rpc_port")
  "$BIN" start --home "${HOMES[$i]}" >"$TMP_DIR/node-$i.log" 2>&1 &
  PIDS+=("$!")
done

echo "Waiting for three local validators to reach stable consensus and serve state queries"
python3 - "${RPC_PORTS[@]}" "${ADDRS[0]}" <<'PY'
import json
import sys
import time
import urllib.error
import urllib.request

ports = [int(value) for value in sys.argv[1:4]]
sender = sys.argv[4]
api_port = 1317
end = time.monotonic() + 120
last = "nodes have not started yet"
balance_url = f"http://127.0.0.1:{api_port}/cosmos/bank/v1beta1/balances/{sender}"

while time.monotonic() < end:
    statuses = []
    peers = []
    try:
        for port in ports:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/status", timeout=2) as response:
                status = json.load(response)["result"]["sync_info"]
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/net_info", timeout=2) as response:
                net = json.load(response)["result"]
            statuses.append(int(status["latest_block_height"]))
            peers.append(int(net["n_peers"]))
        if (
            all(height >= 4 for height in statuses)
            and max(statuses) - min(statuses) <= 1
            and all(count >= 2 for count in peers)
        ):
            with urllib.request.urlopen(balance_url, timeout=3) as response:
                balances = json.load(response).get("balances", [])
            amounts = {coin["denom"]: coin["amount"] for coin in balances}
            if amounts.get("utest") == "900000000":
                print(
                    f"3 validators reached heights {statuses}, each sees both peers, "
                    "and committed bank state is queryable"
                )
                raise SystemExit(0)
            last = f"heights={statuses}, peer_counts={peers}, sender_balances={amounts}"
        else:
            last = f"heights={statuses}, peer_counts={peers}"
    except urllib.error.HTTPError as error:
        body = error.read().decode("utf-8", errors="replace").replace("\n", " ").replace("\r", " ").strip()
        last = f"HTTP {error.code}: {body[:500]}"
    except (OSError, ValueError, KeyError, urllib.error.URLError) as error:
        last = str(error)
    time.sleep(1)

raise SystemExit(f"timed out waiting for three-node consensus and stable state queries: {last}")
PY

# Exercise one ordinary SDK bank transfer and verify the recipient state via another validator's API.
RPC_PORT="${RPC_PORTS[0]}"
API_PORT=1327
TX_SENT=0
for attempt in $(seq 1 20); do
  if "$BIN" tx bank send "${ADDRS[0]}" "${ADDRS[1]}" 5utest \
    --chain-id "$CHAIN_ID" \
    --keyring-backend test \
    --home "${HOMES[0]}" \
    --node "tcp://127.0.0.1:$RPC_PORT" \
    --gas 200000 \
    --fees 0utest \
    --broadcast-mode sync \
    --yes \
    --output json >"$TMP_DIR/transfer.json" 2>"$TMP_DIR/transfer.stderr"; then
    cat "$TMP_DIR/transfer.json"
    cat "$TMP_DIR/transfer.stderr" >&2
    TX_SENT=1
    break
  else
    tx_status=$?
  fi

  if grep -Eq 'failed to load state at height .*version does not exist' "$TMP_DIR/transfer.stderr"; then
    echo "App-state commit raced the bank-send account query; retrying ($attempt/20)" >&2
    sleep 1
  else
    cat "$TMP_DIR/transfer.json"
    cat "$TMP_DIR/transfer.stderr" >&2
    exit "$tx_status"
  fi
done
if (( TX_SENT == 0 )); then
  cat "$TMP_DIR/transfer.stderr" >&2
  echo "bank-send account query did not stabilize after 20 attempts" >&2
  exit 1
fi

python3 - "${ADDRS[1]}" "$API_PORT" <<'PY'
import json
import sys
import time
import urllib.error
import urllib.request

address, api_port = sys.argv[1], int(sys.argv[2])
expected = "900000005"  # 1,000,000,000 initial less 100,000,000 self-bond plus 5 sent.
url = f"http://127.0.0.1:{api_port}/cosmos/bank/v1beta1/balances/{address}"
end = time.monotonic() + 60
last = "recipient balance has not updated yet"

while time.monotonic() < end:
    try:
        with urllib.request.urlopen(url, timeout=3) as response:
            balances = json.load(response).get("balances", [])
        amounts = {coin["denom"]: coin["amount"] for coin in balances}
        if amounts.get("utest") == expected:
            print("standard SDK bank transfer committed and visible from the local API")
            raise SystemExit(0)
        last = f"recipient balances: {amounts}"
    except (OSError, ValueError, KeyError, urllib.error.URLError) as error:
        last = str(error)
    time.sleep(1)

raise SystemExit(f"timed out waiting for the bank transfer: {last}")
PY
