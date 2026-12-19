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
  trap - EXIT INT TERM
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
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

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

# Use Pebble for application state so IAVL's zero-byte empty roots remain
# readable in untouched module stores during historical queries. Keep listeners
# loopback-only and give each local process unique ports.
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
            "": {
                "minimum-gas-prices": "0utest",
                "inter-block-cache": False,
                "app-db-backend": "pebbledb",
            },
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

echo "Waiting for three local validators to advance together and serve committed state"
python3 - "${RPC_PORTS[@]}" 1317 1327 1337 "${ADDRS[0]}" "$TMP_DIR/sender-account.txt" "$CHAIN_ID" <<'PY'
import json
from pathlib import Path
import sys
import time
import urllib.error
import urllib.request

rpc_ports = [int(value) for value in sys.argv[1:4]]
api_ports = [int(value) for value in sys.argv[4:7]]
sender = sys.argv[7]
account_file = Path(sys.argv[8])
expected_chain_id = sys.argv[9]
end = time.monotonic() + 120
last = "nodes have not started yet"
baseline_height = None
healthy_samples = 0


def get_json(api_port, path, height=None):
    headers = {}
    if height is not None:
        headers["x-cosmos-block-height"] = str(height)
    request = urllib.request.Request(
        f"http://127.0.0.1:{api_port}{path}", headers=headers
    )
    with urllib.request.urlopen(request, timeout=3) as response:
        if height is not None:
            returned_height = response.headers.get("x-cosmos-block-height")
            if returned_height != str(height):
                raise AssertionError(
                    f"historical query {path} requested height {height}, "
                    f"but response header x-cosmos-block-height was {returned_height!r}"
                )
        return json.load(response)


def balances_at(api_port, address, height):
    payload = get_json(
        api_port,
        f"/cosmos/bank/v1beta1/balances/{address}",
        height,
    )
    return {coin["denom"]: coin["amount"] for coin in payload.get("balances", [])}


while time.monotonic() < end:
    statuses = []
    chain_ids = []
    peer_counts = []
    try:
        for port in rpc_ports:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/status", timeout=2) as response:
                status_response = json.load(response)["result"]
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/net_info", timeout=2) as response:
                net = json.load(response)["result"]
            statuses.append(int(status_response["sync_info"]["latest_block_height"]))
            chain_ids.append(status_response["node_info"]["network"])
            peer_counts.append(int(net["n_peers"]))
    except (OSError, ValueError, KeyError, urllib.error.URLError) as error:
        baseline_height = None
        healthy_samples = 0
        last = str(error)
        time.sleep(1)
        continue

    healthy = (
        all(chain_id == expected_chain_id for chain_id in chain_ids)
        and all(height >= 4 for height in statuses)
        and max(statuses) - min(statuses) <= 1
        and all(count >= 2 for count in peer_counts)
    )
    if not healthy:
        baseline_height = None
        healthy_samples = 0
        last = (
            f"expected_chain_id={expected_chain_id!r}, chain_ids={chain_ids}, "
            f"heights={statuses}, peer_counts={peer_counts}"
        )
        time.sleep(1)
        continue

    current_minimum = min(statuses)
    if baseline_height is None:
        baseline_height = current_minimum
        healthy_samples = 0
    healthy_samples += 1
    query_height = current_minimum - 1

    # Require the validators to stay connected, advance by multiple blocks,
    # and answer historical queries at a common committed height. Pinning the
    # query one block behind the minimum Comet height avoids racing the app's
    # in-progress latest-height commit.
    if healthy_samples >= 3 and current_minimum >= baseline_height + 2:
        try:
            sender_balances = [
                balances_at(api_port, sender, query_height)
                for api_port in api_ports
            ]
            if not all(amounts.get("utest") == "900000000" for amounts in sender_balances):
                last = (
                    f"heights={statuses}, peer_counts={peer_counts}, "
                    f"query_height={query_height}, sender_balances={sender_balances}"
                )
                time.sleep(1)
                continue

            account_payload = get_json(
                api_ports[0],
                f"/cosmos/auth/v1beta1/accounts/{sender}",
                query_height,
            )
            account = account_payload.get("account")
            if not isinstance(account, dict):
                raise ValueError(f"unexpected account response: {account_payload}")
            account_number = int(account["account_number"])
            sequence = int(account["sequence"])
            account_file.write_text(f"{account_number} {sequence}\n")
            print(
                f"3 validators on chain {expected_chain_id} advanced together to heights {statuses}, "
                f"each sees both peers, and all three APIs returned the sender's committed bank state at height {query_height} "
                "with matching x-cosmos-block-height response headers"
            )
            raise SystemExit(0)
        except urllib.error.HTTPError as error:
            body = error.read().decode("utf-8", errors="replace").replace("\n", " ").replace("\r", " ").strip()
            last = (
                f"heights={statuses}, peer_counts={peer_counts}, query_height={query_height}, "
                f"HTTP {error.code}: {body[:500]}"
            )
        except (OSError, ValueError, KeyError, TypeError, urllib.error.URLError) as error:
            last = f"height {query_height}: {error}"
    else:
        last = f"heights={statuses}, peer_counts={peer_counts}, stable_samples={healthy_samples}"
    time.sleep(1)

raise SystemExit(f"timed out waiting for advancing consensus and queryable committed bank state: {last}")
PY

# The pinned historical query above supplied the account number and sequence.
# Use them for offline signing so the bank-send command does not make a second,
# unpinned latest-state query while the nodes are committing the next block.
read -r ACCOUNT_NUMBER ACCOUNT_SEQUENCE < "$TMP_DIR/sender-account.txt"
RPC_PORT="${RPC_PORTS[0]}"
if "$BIN" tx bank send "${ADDRS[0]}" "${ADDRS[1]}" 5utest \
  --chain-id "$CHAIN_ID" \
  --keyring-backend test \
  --home "${HOMES[0]}" \
  --node "tcp://127.0.0.1:$RPC_PORT" \
  --account-number "$ACCOUNT_NUMBER" \
  --sequence "$ACCOUNT_SEQUENCE" \
  --offline \
  --gas 200000 \
  --fees 0utest \
  --broadcast-mode sync \
  --yes \
  --output json >"$TMP_DIR/transfer.json" 2>"$TMP_DIR/transfer.stderr"; then
  cat "$TMP_DIR/transfer.json"
  cat "$TMP_DIR/transfer.stderr" >&2
else
  tx_status=$?
  cat "$TMP_DIR/transfer.json"
  cat "$TMP_DIR/transfer.stderr" >&2
  exit "$tx_status"
fi

python3 - "${RPC_PORTS[@]}" 1317 1327 1337 "${ADDRS[0]}" "${ADDRS[1]}" "$CHAIN_ID" <<'PY'
import json
import sys
import time
import urllib.error
import urllib.request

rpc_ports = [int(value) for value in sys.argv[1:4]]
api_ports = [int(value) for value in sys.argv[4:7]]
sender, recipient = sys.argv[7:9]
expected_chain_id = sys.argv[9]
expected_sender = "899999995"
expected_recipient = "900000005"
end = time.monotonic() + 120
last = "the bank transfer has not appeared in committed state yet"


def get_json(api_port, path, height):
    request = urllib.request.Request(
        f"http://127.0.0.1:{api_port}{path}",
        headers={"x-cosmos-block-height": str(height)},
    )
    with urllib.request.urlopen(request, timeout=3) as response:
        returned_height = response.headers.get("x-cosmos-block-height")
        if returned_height != str(height):
            raise AssertionError(
                f"historical query {path} requested height {height}, "
                f"but response header x-cosmos-block-height was {returned_height!r}"
            )
        return json.load(response)


def balance_at(api_port, address, height):
    payload = get_json(
        api_port,
        f"/cosmos/bank/v1beta1/balances/{address}",
        height,
    )
    return {
        coin["denom"]: coin["amount"]
        for coin in payload.get("balances", [])
    }


while time.monotonic() < end:
    statuses = []
    chain_ids = []
    peer_counts = []
    try:
        for port in rpc_ports:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/status", timeout=2) as response:
                status_response = json.load(response)["result"]
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/net_info", timeout=2) as response:
                net = json.load(response)["result"]
            statuses.append(int(status_response["sync_info"]["latest_block_height"]))
            chain_ids.append(status_response["node_info"]["network"])
            peer_counts.append(int(net["n_peers"]))

        if (
            all(chain_id == expected_chain_id for chain_id in chain_ids)
            and max(statuses) - min(statuses) <= 1
            and all(count >= 2 for count in peer_counts)
        ):
            query_height = min(statuses) - 1
            if query_height >= 1:
                sender_balances = balance_at(api_ports[0], sender, query_height)
                recipient_balances = balance_at(api_ports[1], recipient, query_height)
                if (
                    sender_balances.get("utest") == expected_sender
                    and recipient_balances.get("utest") == expected_recipient
                ):
                    print(
                        f"ordinary SDK bank transfer committed on chain {expected_chain_id} at queryable height {query_height}; "
                        "sender and recipient balances match across two validators, "
                        "with matching x-cosmos-block-height response headers"
                    )
                    raise SystemExit(0)
                last = (
                    f"heights={statuses}, peer_counts={peer_counts}, query_height={query_height}, "
                    f"sender_balances={sender_balances}, recipient_balances={recipient_balances}"
                )
        else:
            last = (
                f"expected_chain_id={expected_chain_id!r}, chain_ids={chain_ids}, "
                f"heights={statuses}, peer_counts={peer_counts}"
            )
    except urllib.error.HTTPError as error:
        body = error.read().decode("utf-8", errors="replace").replace("\n", " ").replace("\r", " ").strip()
        last = f"HTTP {error.code}: {body[:500]}"
    except (OSError, ValueError, KeyError, TypeError, urllib.error.URLError) as error:
        last = str(error)
    time.sleep(1)

raise SystemExit(f"timed out waiting for the bank transfer: {last}")
PY

# Give one equal-power validator a separate P2P listener and no peers. This is
# a one-versus-two local network partition without requiring firewall access.
OFFLINE_INDEX=2
offline_pid="${PIDS[$OFFLINE_INDEX]}"
kill "$offline_pid" 2>/dev/null || true
wait "$offline_pid" 2>/dev/null || true
PIDS[$OFFLINE_INDEX]=""

PARTITION_CONFIG="${HOMES[$OFFLINE_INDEX]}/config/config.toml"
cp "$PARTITION_CONFIG" "$PARTITION_CONFIG.before-partition"
python3 - "$PARTITION_CONFIG" "$((27656 + OFFLINE_INDEX * 100))" <<'PY'
import json
from pathlib import Path
import sys

config_path = Path(sys.argv[1])
isolated_port = int(sys.argv[2])
changes = {
    "laddr": f"tcp://127.0.0.1:{isolated_port}",
    "persistent_peers": "",
    "seeds": "",
    "pex": False,
    "addr_book_file": str(config_path.parent / "addrbook-partition.json"),
}
lines = config_path.read_text().splitlines()
section = ""
found = set()
output = []
for line in lines:
    stripped = line.strip()
    if stripped.startswith("[") and stripped.endswith("]"):
        section = stripped[1:-1]
    key = stripped.split("=", 1)[0].strip() if "=" in stripped else ""
    if section == "p2p" and key in changes:
        output.append(f"{key} = {json.dumps(changes[key])}")
        found.add(key)
    else:
        output.append(line)
missing = set(changes) - found
if missing:
    raise SystemExit(f"missing p2p config keys: {', '.join(sorted(missing))}")
config_path.write_text("\n".join(output) + "\n")
PY

"$BIN" start --home "${HOMES[$OFFLINE_INDEX]}" >"$TMP_DIR/node-$OFFLINE_INDEX-partition.log" 2>&1 &
PIDS[$OFFLINE_INDEX]="$!"

python3 - "${RPC_PORTS[@]}" "$CHAIN_ID" "$TMP_DIR/quorum-baseline.txt" <<'PY'
import json
from pathlib import Path
import sys
import time
import urllib.error
import urllib.request

rpc_ports = [int(value) for value in sys.argv[1:4]]
expected_chain_id = sys.argv[4]
baseline_file = Path(sys.argv[5])
end = time.monotonic() + 90
last = "waiting for the isolated validator and connected pair to stabilize"
stable_heights = None
stable_samples = 0

while time.monotonic() < end:
    statuses = []
    chain_ids = []
    peer_counts = []
    try:
        for port in rpc_ports:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/status", timeout=2) as response:
                status = json.load(response)["result"]
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/net_info", timeout=2) as response:
                net = json.load(response)["result"]
            statuses.append(int(status["sync_info"]["latest_block_height"]))
            chain_ids.append(status["node_info"]["network"])
            peer_counts.append(int(net["n_peers"]))

        partition_healthy = (
            all(chain_id == expected_chain_id for chain_id in chain_ids)
            and max(statuses) - min(statuses) <= 1
            and peer_counts[0] >= 1
            and peer_counts[1] >= 1
            and peer_counts[2] == 0
        )
        if not partition_healthy:
            stable_heights = None
            stable_samples = 0
            last = f"chain_ids={chain_ids}, heights={statuses}, peer_counts={peer_counts}"
        else:
            current_heights = tuple(statuses)
            if current_heights == stable_heights:
                stable_samples += 1
            else:
                stable_heights = current_heights
                stable_samples = 1
            last = f"heights={statuses}, peer_counts={peer_counts}, stable_samples={stable_samples}"
            if stable_samples >= 10:
                baseline_file.write_text(f"{min(statuses)}\n")
                print(
                    f"one validator remained P2P-isolated while the connected pair lost quorum and made no commits "
                    f"for {stable_samples - 1} seconds; baseline height {min(statuses)}"
                )
                break
    except (OSError, ValueError, KeyError, TypeError, urllib.error.URLError) as error:
        stable_heights = None
        stable_samples = 0
        last = str(error)
    time.sleep(1)
else:
    raise SystemExit(f"partition/quorum-loss check did not observe a stable halt: {last}")
PY

partition_pid="${PIDS[$OFFLINE_INDEX]}"
kill "$partition_pid" 2>/dev/null || true
wait "$partition_pid" 2>/dev/null || true
PIDS[$OFFLINE_INDEX]=""
mv "$PARTITION_CONFIG.before-partition" "$PARTITION_CONFIG"
"$BIN" start --home "${HOMES[$OFFLINE_INDEX]}" >"$TMP_DIR/node-$OFFLINE_INDEX-recovery.log" 2>&1 &
PIDS[$OFFLINE_INDEX]="$!"

python3 - "${RPC_PORTS[@]}" 1317 1327 1337 "${ADDRS[0]}" "${ADDRS[1]}" "$CHAIN_ID" "$TMP_DIR/quorum-baseline.txt" <<'PY'
import json
from pathlib import Path
import sys
import time
import urllib.error
import urllib.request

rpc_ports = [int(value) for value in sys.argv[1:4]]
api_ports = [int(value) for value in sys.argv[4:7]]
sender, recipient = sys.argv[7:9]
expected_chain_id = sys.argv[9]
baseline_height = int(Path(sys.argv[10]).read_text().strip())
end = time.monotonic() + 120
last = "reconnected validator has not caught up and resumed consensus"


def get_json(api_port, path, height):
    request = urllib.request.Request(
        f"http://127.0.0.1:{api_port}{path}",
        headers={"x-cosmos-block-height": str(height)},
    )
    with urllib.request.urlopen(request, timeout=3) as response:
        returned_height = response.headers.get("x-cosmos-block-height")
        if returned_height != str(height):
            raise AssertionError(
                f"historical query {path} requested height {height}, "
                f"but response header x-cosmos-block-height was {returned_height!r}"
            )
        return json.load(response)


def balance_at(api_port, address, height):
    payload = get_json(api_port, f"/cosmos/bank/v1beta1/balances/{address}", height)
    return {coin["denom"]: coin["amount"] for coin in payload.get("balances", [])}


while time.monotonic() < end:
    statuses = []
    chain_ids = []
    peer_counts = []
    try:
        for port in rpc_ports:
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/status", timeout=2) as response:
                status = json.load(response)["result"]
            with urllib.request.urlopen(f"http://127.0.0.1:{port}/net_info", timeout=2) as response:
                net = json.load(response)["result"]
            statuses.append(int(status["sync_info"]["latest_block_height"]))
            chain_ids.append(status["node_info"]["network"])
            peer_counts.append(int(net["n_peers"]))

        healthy_network = (
            all(chain_id == expected_chain_id for chain_id in chain_ids)
            and max(statuses) - min(statuses) <= 1
            and all(count >= 2 for count in peer_counts)
            and min(statuses) >= baseline_height + 2
        )
        if healthy_network:
            query_height = min(statuses) - 1
            sender_balances = balance_at(api_ports[0], sender, query_height)
            recipient_balances = balance_at(api_ports[1], recipient, query_height)
            if (
                sender_balances.get("utest") == "899999995"
                and recipient_balances.get("utest") == "900000005"
            ):
                print(
                    f"reconnected validator caught up from height {baseline_height}; all three validators resumed commits "
                    f"at heights {statuses}, and transfer state remained queryable at height {query_height}"
                )
                break
            last = (
                f"heights={statuses}, peer_counts={peer_counts}, query_height={query_height}, "
                f"sender_balances={sender_balances}, recipient_balances={recipient_balances}"
            )
        else:
            last = f"chain_ids={chain_ids}, heights={statuses}, peer_counts={peer_counts}, baseline={baseline_height}"
    except urllib.error.HTTPError as error:
        body = error.read().decode("utf-8", errors="replace").replace("\n", " ").replace("\r", " ").strip()
        last = f"HTTP {error.code}: {body[:500]}"
    except (OSError, ValueError, KeyError, TypeError, urllib.error.URLError) as error:
        last = str(error)
    time.sleep(1)
else:
    raise SystemExit(f"timed out waiting for partition recovery and catch-up: {last}")
PY
