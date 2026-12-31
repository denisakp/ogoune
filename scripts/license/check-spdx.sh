#!/usr/bin/env bash
# check-spdx.sh — single-licence guard (ADR 0014)
#
# The whole repository is Apache 2.0. This fails if the former Enterprise
# licence comes back:
#   1. the internal/ee/ directory or the LICENSE.ee file exists;
#   2. any file carries an SPDX header naming the EE licence.
#
# Rule 2 targets the header form only. Prose mentions (ADRs, changelog,
# release notes) are history and harmless.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$REPO_ROOT"

EE_ID="LicenseRef-Ogoune-EE"
HEADER_RE="^[[:space:]]*(//|--|#|/?\*|<!--)[[:space:]]*SPDX-License-Identifier:[[:space:]]*${EE_ID}"

fail=0

while IFS= read -r f; do
  if [ -n "$f" ] && [ -e "$f" ]; then
    printf '::error file=%s::belongs to the removed Enterprise Edition — everything is Apache 2.0 (ADR 0014)\n' "$f"
    fail=1
  fi
done < <(git ls-files --cached --others --exclude-standard -- LICENSE.ee internal/ee)

# git grep exits 1 on "no match" and >1 on a real error; only the first is fine.
rc=0
leaks="$(git grep --untracked -lE -e "$HEADER_RE")" || rc=$?
if [ "$rc" -gt 1 ]; then
  printf 'single-licence: git grep failed (exit %d)\n' "$rc" >&2
  exit 2
fi
while IFS= read -r f; do
  [ -n "$f" ] || continue
  printf '::error file=%s::SPDX header names the removed EE licence — everything is Apache 2.0 (ADR 0014)\n' "$f"
  fail=1
done <<< "$leaks"

if [ "$fail" -eq 0 ]; then
  printf 'single-licence: OK — no Enterprise licence in the tree\n' >&2
  exit 0
fi

printf 'single-licence: FAILED\n' >&2
exit 1
