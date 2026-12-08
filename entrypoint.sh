#!/bin/sh
set -e

export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"
export SERVER_PORT="${PORT:-${SERVER_PORT:-8000}}"
export CACHE_STORE="${CACHE_STORE:-database}"

./app migrate --force
exec ./app "$@"
