#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
out=$(printf "Acme\tpitched\t5\t3\nBeta\tresearched\t0\t2\nCore\tpitched\t12\t1\nDuo\treplied\t2\t3\n" | bash tools/sponsor_tracker.sh)
echo "$out"
grep -q $'Core\tfinal_follow_up_then_close\t-2' <<<"$out"
grep -q $'Acme\tfollow_up_1\t-1' <<<"$out"
grep -q $'Beta\tpitch\t0' <<<"$out"
grep -q $'Duo\tsend_proposal\t1' <<<"$out"
# most overdue first
[ "$(head -1 <<<"$out" | cut -f1)" = "Core" ]
echo OK
