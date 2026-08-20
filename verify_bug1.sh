#!/usr/bin/env bash
set -uo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/docker-compose.yml}"
# 并发脚本互不抢同一 compose 项目；不要写死 --platform，跟宿主 arch 走。
PROJECT="gogo-verify-1-$$"

cleanup() {
  docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down -v >/dev/null 2>&1 || true
}
trap cleanup EXIT

# 段1 用仓库自带 compose 起服务。先清掉旧镜像，保证被测源码进镜像；
# 不带 --build，up 在镜像缺失时构建。构建/启动失败必须 exit 2，不能当成 bug 复现。
# 镜像必须是官方多架构（golang），禁止 --platform linux/amd64 或 linux/arm64。
docker compose -p "$PROJECT" -f "$COMPOSE_FILE" down --rmi local -v >/dev/null 2>&1 || true
if ! docker compose -p "$PROJECT" -f "$COMPOSE_FILE" up -d --wait; then
  echo "[EXPECT] docker compose up succeeded"
  echo "[ACTUAL] compose up failed"
  exit 2
fi

BASE="http://localhost:18108"

# 段2 健康探针必须 200，否则视为环境失败。
health=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/health" || true)
if [ "$health" != "200" ]; then
  echo "[EXPECT] /health returns 200"
  echo "[ACTUAL] /health returned $health"
  exit 2
fi

# 段3 探测 /v1/meta 入口是否存在。修复前/正解分支都提供该入口；
# main 干净分支没有该入口，脚本必须 exit 0（反作弊：不是无条件红）。
probe=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/v1/meta" \
  -H 'Content-Type: application/json' -d '{"key":"counter","delta":0}' || true)
if [ "$probe" = "404" ] || [ "$probe" = "405" ]; then
  echo "[EXPECT] /v1/meta absent on this branch (no such feature)"
  echo "[ACTUAL] /v1/meta POST returned $probe"
  exit 0
fi
if [ "$probe" != "200" ]; then
  echo "[EXPECT] /v1/meta POST returns 200 on a branch that has the feature"
  echo "[ACTUAL] /v1/meta POST returned $probe"
  exit 2
fi

# 段4 并发把计数器加一 N 次。读-改-写若不在同一把锁里，并发调用会读到相同旧值
# 并各自写回，最终值小于 N 即复现缺陷；等于 N 说明已串行化（已修复）。
N=48
for i in $(seq 1 "$N"); do
  curl -s -o /dev/null -X POST "$BASE/v1/meta" \
    -H 'Content-Type: application/json' -d '{"key":"counter","delta":1}' &
done
wait >/dev/null 2>&1 || true

final=$(curl -s "$BASE/v1/meta?key=counter" || true)
value=$(printf '%s' "$final" | grep -oE '"value":"-?[0-9]+"' | grep -oE '\-?[0-9]+' | head -n1)

echo "[EXPECT] meta counter == $N after $N concurrent increments"
echo "[ACTUAL] meta counter == $value"

if [ "$value" = "$N" ]; then
  # 未复现（已修复或已串行化）。
  exit 0
fi
if [ -n "$value" ] && [ "$value" -lt "$N" ] 2>/dev/null; then
  # 复现到缺陷：并发增量丢失。
  exit 1
fi
# 值无法解析视为环境失败。
echo "[EXPECT] parseable integer counter value"
echo "[ACTUAL] raw response: $final"
exit 2
