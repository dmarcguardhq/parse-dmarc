#!/usr/bin/env bash
# Builds the release image (Dockerfile.goreleaser) around a linux/amd64 binary
# and checks that it serves MCP on a fresh named volume.
# Usage: scripts/smoke-release-image.sh <path-to-linux-amd64-binary>
set -euo pipefail

bin="${1:?usage: $0 <path-to-linux-amd64-binary>}"
root="$(cd "$(dirname "$0")/.." && pwd)"
suffix="$$-$(date +%s)"
image="parse-dmarc:smoke-$suffix"
volume="parse-dmarc-smoke-$suffix"
ctx="$(mktemp -d)"
out="$(mktemp)"
err="$(mktemp)"

cleanup() {
  docker volume rm "$volume" >/dev/null 2>&1 || true
  docker image rm "$image" >/dev/null 2>&1 || true
  rm -rf "$ctx" "$out" "$err"
}
trap cleanup EXIT

mkdir -p "$ctx/linux/amd64"
cp "$bin" "$ctx/linux/amd64/parse-dmarc"
# --load: a container-driver builder does not put the image in the local store.
docker buildx build --load --platform linux/amd64 \
  -f "$root/Dockerfile.goreleaser" -t "$image" "$ctx"
docker volume create "$volume" >/dev/null

{
  echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"smoke","version":"0"}}}'
  echo '{"jsonrpc":"2.0","method":"notifications/initialized"}'
  echo '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
  sleep 5
  echo '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_statistics","arguments":{}}}'
  sleep 10
} | docker run --rm -i --mount "type=volume,src=$volume,dst=/data" "$image" --mcp >"$out" 2>"$err" || true

fail() {
  echo "FAIL: $1" >&2
  echo "--- server stderr ---" >&2
  cat "$err" >&2
  exit 1
}

want="get_statistics get_reports get_report_by_id get_top_source_ips get_domain_stats get_org_stats get_spf_stats get_dkim_stats parse_dmarc_report"
got="$(jq -rs '[.[] | select(.id == 2) | .result.tools[].name] | sort | join(" ")' "$out" 2>/dev/null || true)"
[ "$got" = "$(tr ' ' '\n' <<<"$want" | sort | paste -sd' ')" ] || fail "tools/list returned: '$got'"

jq -es '[.[] | select(.id == 3)] | length == 1 and (.[0] | has("error") | not) and (.[0].result.isError != true)' "$out" >/dev/null ||
  fail "get_statistics failed or did not answer"

docker run --rm --mount "type=volume,src=$volume,dst=/data" busybox:stable test -f /data/parse-dmarc.db ||
  fail "/data/parse-dmarc.db missing from the volume"

echo "OK: $image serves MCP on a fresh volume"
