#!/usr/bin/env bash
# Genera dati di test per zipper in ./test-data
set -euo pipefail

ROOT="test-data"
rm -rf "$ROOT"
mkdir -p "$ROOT"
cd "$ROOT"

# ---------- Cartella progetto di esempio ----------
mkdir -p progetto/src/moduli progetto/docs progetto/vuota progetto/.git
echo "# Progetto di test" > progetto/README.md
echo 'print("hello from zipper")' > progetto/src/main.py
echo 'def util(): return 42' > progetto/src/moduli/util.py
echo "Documentazione" > progetto/docs/guida.txt
echo "log di debug" > progetto/debug.log           # da escludere con -x "*.log"
echo "ref: main" > progetto/.git/HEAD              # da escludere con -x ".git"
: > progetto/vuoto.txt                             # file a zero byte

# ---------- File con caratteri speciali ----------
mkdir -p "nomi strani"
echo "spazi nel nome" > "nomi strani/file con spazi.txt"
echo "accenti" > "nomi strani/perché è così.txt"

# ---------- File singolo e file binario ----------
echo "file singolo di test" > singolo.txt
head -c 1048576 /dev/urandom > binario_1MB.bin 2>/dev/null || \
  dd if=/dev/urandom of=binario_1MB.bin bs=1024 count=1024 status=none

# ---------- Archivi di esempio (per testare extract e list) ----------
mkdir -p esempi
cd esempi
# Zip creato con il comando standard, per confronto
(cd ../progetto && zip -qr ../esempi/progetto_ref.zip .) 2>/dev/null || \
  echo "(zip non installato: salto progetto_ref.zip)"
tar -czf progetto_ref.tar.gz -C ../progetto .
tar -cf progetto_ref.tar -C ../progetto .
cd ..

# ---------- Archivio con percorsi pericolosi (test zip-slip) ----------
# Crea un tar con un percorso che tenta di uscire dalla destinazione.
# zipper DEVE rifiutarlo con "percorso fuori dalla destinazione".
mkdir -p evil/payload
echo "non dovrebbe uscire" > evil/payload/pwn.txt
tar -cf esempi/malevolo.tar -C evil --transform 's,^payload/pwn.txt,../../pwn.txt,' payload 2>/dev/null || \
  echo "(--transform non supportato, salto malevolo.tar)"
rm -rf evil

# ---------- Archivio corrotto (test gestione errori) ----------
echo "questo non e' un archivio valido" > esempi/corrotto.zip
echo "nemmeno questo" > esempi/corrotto.tar.gz

echo ""
echo "Dati di test generati in: $(pwd)"
echo ""
find . -not -path '*/.git/*' | sort