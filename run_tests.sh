#!/usr/bin/env bash
# Test end-to-end di zipper. Uso: ./run_tests.sh
set -u
cd "$(dirname "$0")"

# ---------- Rilevamento Go e sistema operativo ----------
# Su Windows (Git Bash) usa il percorso di default, oppure GO_BIN se impostato:
#   GO_BIN="/c/Program Files/Go/bin/go.exe" ./run_tests.sh
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*)
    EXE=.exe
    GO=${GO_BIN:-"/c/Program Files/Go/bin/go.exe"}
    ;;
  *)
    EXE=""
    GO=${GO_BIN:-go}
    ;;
esac

if ! command -v "$GO" >/dev/null 2>&1 && [ ! -x "$GO" ]; then
  echo "Go non trovato: $GO"
  echo "Imposta GO_BIN, es. GO_BIN=\"/c/Program Files/Go/bin/go.exe\" ./run_tests.sh"
  exit 1
fi

[ -d test-data ] || ./make_testdata.sh >/dev/null
"$GO" build -o "zipper$EXE" . || { echo "build fallito"; exit 1; }

Z=./zipper$EXE
T=test-data
W=$(mktemp -d)
trap 'rm -rf "$W"' EXIT
pass=0; fail=0; skip=0

ok()   { echo "PASS  $1"; pass=$((pass+1)); }
ko()   { echo "FAIL  $1"; fail=$((fail+1)); }
skip() { echo "SKIP  $1"; skip=$((skip+1)); }

# expect_ok NOME cmd...   il comando deve riuscire
expect_ok() {
  local n=$1; shift
  if "$@" >"$W/out" 2>&1; then ok "$n"; else ko "$n"; sed 's/^/      /' "$W/out"; fi
}
# expect_fail NOME cmd...   il comando deve fallire
expect_fail() {
  local n=$1; shift
  if "$@" >"$W/out" 2>&1; then ko "$n (doveva fallire)"; else ok "$n"; fi
}
# check NOME cmd...   verifica una condizione
check() {
  local n=$1; shift
  if "$@"; then ok "$n"; else ko "$n"; fi
}

has_entry()   { $Z list "$1" | grep -qF -- "$2"; }
lacks_entry() { ! $Z list "$1" | grep -qF -- "$2"; }

echo "== 1. CLI =="
expect_ok "version" $Z version
check "version stampa il nome" grep -q zipper <($Z version)
expect_ok "help" $Z help

echo "== 2. Creazione con esclusioni, per formato =="
for ext in zip tar tar.gz; do
  a=$W/exc.$ext
  expect_ok "create $ext con -x" $Z create -f -x "*.log" -x ".git" "$a" "$T/progetto"
  check "$ext: esclude *.log"              lacks_entry "$a" debug.log
  check "$ext: esclude .git"               lacks_entry "$a" .git/
  check "$ext: contiene src/main.py"       has_entry   "$a" src/main.py
  check "$ext: preserva file vuoto"        has_entry   "$a" vuoto.txt
  check "$ext: preserva directory vuota"   has_entry   "$a" vuota/
done

echo "== 3. Archivio che include sé stesso =="
a=$T/progetto/auto.tar.gz
rm -f "$a"
expect_ok "create dentro l'input" $Z create -f "$a" "$T/progetto"
check "auto.tar.gz escluso da sé stesso" lacks_entry "$a" auto.tar.gz
rm -f "$a"

echo "== 4. Overwrite =="
o=$W/over.zip
expect_ok   "create iniziale"              $Z create "$o" "$T/singolo.txt"
expect_fail "create senza -f su esistente" $Z create "$o" "$T/singolo.txt"
expect_ok   "create con -f"                $Z create -f "$o" "$T/singolo.txt"
expect_ok   "extract iniziale"             $Z extract -C "$W/ov" "$o"
expect_fail "extract senza -f su esistente" $Z extract -C "$W/ov" "$o"
expect_ok   "extract con -f"               $Z extract -f -C "$W/ov" "$o"

echo "== 5. Round-trip e integrità dei contenuti =="
for ext in zip tar tar.gz; do
  rt=$W/rt.$ext
  rd=$W/rt_$ext
  expect_ok "create $ext (progetto)" $Z create -f -x "*.log" -x ".git" "$rt" "$T/progetto"
  expect_ok "extract $ext (progetto)" $Z extract -C "$rd" "$rt"
  check "$ext: main.py identico"         cmp -s "$T/progetto/src/main.py" "$rd/$T/progetto/src/main.py"
  check "$ext: file vuoto estratto"      test -f "$rd/$T/progetto/vuoto.txt"
  check "$ext: directory vuota estratta" test -d "$rd/$T/progetto/vuota"
  check "$ext: esclusi non estratti"     test ! -e "$rd/$T/progetto/debug.log"

  bin=$W/bin.$ext
  bd=$W/bin_$ext
  expect_ok "create $ext (binario 1MB)"  $Z create -f "$bin" "$T/binario_1MB.bin"
  expect_ok "extract $ext (binario 1MB)" $Z extract -C "$bd" "$bin"
  check "$ext: binario identico" cmp -s "$T/binario_1MB.bin" "$bd/$T/binario_1MB.bin"
done

echo "== 6. Nomi con spazi e caratteri speciali =="
sp=$W/sp.tar.gz
expect_ok "create cartella con spazi" $Z create -f "$sp" "$T/nomi strani"
check "file con spazi nell'archivio" has_entry "$sp" "file con spazi.txt"
check "accenti preservati"           has_entry "$sp" "perché è così.txt"

echo "== 7. List su archivi di riferimento =="
for f in progetto_ref.zip progetto_ref.tar progetto_ref.tar.gz; do
  if [ -f "$T/esempi/$f" ]; then
    expect_ok "list $f" $Z list "$T/esempi/$f"
  else
    skip "list $f (archivio di riferimento assente)"
  fi
done

echo "== 8. Sicurezza: zip-slip =="
if [ -f "$T/esempi/malevolo.tar" ]; then
  mkdir -p "$W/slip"
  expect_fail "percorso fuori destinazione rifiutato" $Z extract -C "$W/slip" "$T/esempi/malevolo.tar"
  check "nessun file scritto in destinazione" test -z "$(find "$W/slip" -type f)"
  check "nessun pwn.txt fuori destinazione"   test ! -e "$(dirname "$W")/pwn.txt"
else
  skip "zip-slip (malevolo.tar non generato)"
fi

echo "== 9. Errori attesi =="
expect_fail "zip corrotto"                  $Z extract "$T/esempi/corrotto.zip"
expect_fail "tar.gz corrotto"               $Z extract "$T/esempi/corrotto.tar.gz"
expect_fail "formato non supportato"        $Z create "$W/x.rar" "$T/singolo.txt"
expect_fail "input inesistente"             $Z create "$W/x.zip" "$T/inesistente"
expect_fail "archivio inesistente (extract)" $Z extract "$T/inesistente.zip"
expect_fail "nessun input in create"        $Z create "$W/x.zip"
expect_fail "comando sconosciuto"           $Z foo

echo
echo "Risultati: $pass PASS, $fail FAIL, $skip SKIP"
[ "$fail" -eq 0 ]