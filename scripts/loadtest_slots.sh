#!/usr/bin/env bash

set -euo pipefail

base_url="${LOADTEST_BASE_URL:-http://localhost:8080}"
room_id="${LOADTEST_ROOM_ID:-10000000-0000-0000-0000-000000000001}"
requests="${LOADTEST_REQUESTS:-100}"
concurrency="${LOADTEST_CONCURRENCY:-10}"
role="${LOADTEST_ROLE:-user}"

default_date() {
  if date -u -v+1d +%F >/dev/null 2>&1; then
    date -u -v+1d +%F
    return
  fi

  date -u -d tomorrow +%F
}

target_date="${LOADTEST_DATE:-$(default_date)}"
target_url="${base_url%/}/rooms/${room_id}/slots/list?date=${target_date}"

token="$(
  curl -fsS \
    -X POST "${base_url%/}/dummyLogin" \
    -H "Content-Type: application/json" \
    -d "{\"role\":\"${role}\"}" |
    sed -n 's/.*"token":"\([^"]*\)".*/\1/p'
)"

if [[ -z "${token}" ]]; then
  echo "failed to obtain token via /dummyLogin" >&2
  exit 1
fi

tmp_dir="$(mktemp -d)"
trap 'rm -rf "${tmp_dir}"' EXIT

export token
export target_url
export tmp_dir

seq "${requests}" | xargs -I{} -P "${concurrency}" sh -c '
  if ! curl -sS -o /dev/null -w "%{http_code} %{time_total}\n" \
    -H "Authorization: Bearer ${token}" \
    "${target_url}" > "${tmp_dir}/{}.txt"; then
    echo "000 0" > "${tmp_dir}/{}.txt"
  fi
'

result_files=("${tmp_dir}"/*.txt)

success_count="$(
  awk '$1 == 200 { count++ } END { print count + 0 }' "${result_files[@]}"
)"
error_count="$((requests - success_count))"
avg_ms="$(
  awk '{ sum += $2 * 1000 } END { if (NR == 0) { print "0.00"; exit } printf "%.2f", sum / NR }' "${result_files[@]}"
)"
max_ms="$(
  awk 'BEGIN { max = 0 } { value = $2 * 1000; if (value > max) max = value } END { printf "%.2f", max }' "${result_files[@]}"
)"
p95_ms="$(
  awk '{ print $2 * 1000 }' "${result_files[@]}" | sort -n | awk '
    { values[NR] = $1 }
    END {
      if (NR == 0) {
        print "0.00"
        exit
      }

      percentile_index = int((NR * 95 + 99) / 100)
      if (percentile_index < 1) {
        percentile_index = 1
      }
      if (percentile_index > NR) {
        percentile_index = NR
      }

      printf "%.2f", values[percentile_index]
    }
  '
)"

cat <<EOF
load test target: ${target_url}
role: ${role}
requests: ${requests}
concurrency: ${concurrency}
success: ${success_count}
errors: ${error_count}
avg_ms: ${avg_ms}
max_ms: ${max_ms}
p95_ms: ${p95_ms}
EOF
