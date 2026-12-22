#!/bin/sh
# Checks that files which repeat a setting have not drifted apart.
set -eu
cd "$(dirname "$0")/.."
status=0

# The Dockerfile must build with the toolchain versions in mise.toml.
for tool in go node; do
  arg=$(printf '%s_VERSION' "$tool" | tr '[:lower:]' '[:upper:]')
  want=$(sed -n "s/^$tool = \"\(.*\)\"$/\1/p" mise.toml)
  got=$(sed -n "s/^ARG $arg=\(.*\)$/\1/p" Dockerfile)
  if [ -z "$want" ] || [ "$want" != "$got" ]; then
    echo "check-config: Dockerfile has $arg=$got, but mise.toml has $tool = \"$want\"" >&2
    status=1
  fi
done

# Every variable that compose.yaml reads must be documented in .env.example.
variables=$(grep -o '\${[A-Z_]*' compose.yaml | tr -d '${' | sort -u)
[ -n "$variables" ] || { echo 'check-config: found no variables in compose.yaml' >&2; exit 1; }
for name in $variables; do
  if ! grep -Eq "^(# )?$name=" .env.example; then
    echo "check-config: .env.example does not document $name" >&2
    status=1
  fi
done

[ "$status" -ne 0 ] || echo 'check-config: ok'
exit "$status"
