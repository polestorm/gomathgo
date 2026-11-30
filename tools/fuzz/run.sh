#!/bin/sh
# Kampania fuzzingu gomathgo na stacji M5 Pro (darwin/arm64). Commit: bacd0c5
# Sześć fuzzerów biegnie jednocześnie przez 24 h zegarowe (1440 min), razem 10 workerów.
# Binarki są budowane na miejscu z -fuzz (instrumentacja pokrycia).
#
# Kopia skryptu zadania leży w repozytorium jako tools/fuzz/run.sh; na stacji kod jest w src/ (git archive).
# Użycie przez kolejkę: ~/fuzz/queue.sh ~/fuzz/gomathgo/bacd0c5     (./run.sh [MINUTY_NA_FUZZER])
# Dziennik: work/journal.tsv (data, commit, pakiet, fuzzer, sekundy, wykonania, wynik),
# pełne wyjście fuzzerów: work/logs/. Wejście łamiące niezmiennik Go zapisuje w src/<pakiet>/testdata/fuzz/<Fuzzer>/.
set -u
COMMIT=bacd0c5
BASE=$(cd "$(dirname "$0")" && pwd)
WORK=$BASE/work
PER=${1:-1440}
say() { echo "$(date '+%Y-%m-%d %H:%M:%S') $*"; }
mkdir -p "$WORK/logs" "$WORK/cache" "$BASE/bin"
say "gomathgo fuzz: 6 fuzzers x $PER min concurrently, 10 workers in total, darwin-arm64, commit $COMMIT, host $(hostname), $(go version)"
for PAIR in formula:formula mathsvg:mathsvg internal/mathml:internal-mathml internal/opentype:internal-opentype; do
  DIR=${PAIR%%:*}
  BIN=${PAIR##*:}
  ( cd "$BASE/src" && go test -c -fuzz=Fuzz -o "$BASE/bin/$BIN.test" "./$DIR" ) || { say "build failed: $DIR"; exit 1; }
done
one() { # DIR BIN NAME WORKERS
  START=$(date +%s)
  STAMP=$(date '+%Y-%m-%d %H:%M')
  LOG="$WORK/logs/$(date +%Y%m%d-%H%M%S)-$2-$3.log"
  ( cd "$BASE/src/$1" && "$BASE/bin/$2.test" -test.run '^$' -test.fuzz "^$3\$" \
      -test.fuzztime "${PER}m" -test.fuzzminimizetime 10s -test.parallel "$4" -test.timeout 0 \
      -test.fuzzcachedir "$WORK/cache/$2-$3" ) > "$LOG" 2>&1
  RC=$?
  SECS=$(( $(date +%s) - START ))
  EXECS=$(sed -n 's/.*execs: \([0-9][0-9]*\).*/\1/p' "$LOG" | tail -n 1)
  [ -n "$EXECS" ] || EXECS=0
  if grep -q 'not built with coverage instrumentation' "$LOG"; then
    RESULT="FAIL no coverage instrumentation log=$LOG"
  elif [ "$RC" -eq 0 ]; then
    RESULT=ok
  else
    INPUT=$(sed -n 's/.*Failing input written to \([^ ]*\).*/\1/p' "$LOG" | tail -n 1)
    RESULT="FAIL rc=$RC ${INPUT:+input=$1/$INPUT} log=$LOG"
  fi
  printf '%s\t%s\t./%s\t%s\t%s\t%s\t%s\n' "$STAMP" "$COMMIT" "$1" "$3" "$SECS" "$EXECS" "$RESULT" >> "$WORK/journal.tsv"
  say "$3 ($1): ${SECS}s, $EXECS execs, $RESULT"
}
one formula formula FuzzMathML 2 &
one mathsvg mathsvg FuzzFromLaTeX 3 &
one mathsvg mathsvg FuzzFromMathML 2 &
one internal/mathml internal-mathml FuzzParse 1 &
one internal/opentype internal-opentype FuzzParse 1 &
one internal/opentype internal-opentype FuzzOutline 1 &
wait
echo "summary (journal $WORK/journal.tsv):"
LC_ALL=C awk -F '\t' -v c="$COMMIT" '$2 == c { s += $5; e += $6; n++; if ($7 != "ok") f++ }
  END { printf "  %d runs, %.1f h, %d execs, %d failure(s)\n", n, s / 3600, e, f; exit (f > 0) }' "$WORK/journal.tsv"
