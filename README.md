# zipper

Utility da riga di comando, scritta in Go, per creare ed estrarre archivi. Un singolo eseguibile per Linux, Windows e macOS, senza dipendenze esterne per i formati `.zip`, `.tar`, `.tar.gz` e `.tar.zst`.

## Funzionalità

- Creazione ed estrazione di `.zip`, `.tar`, `.tar.gz` (`.tgz`), `.tar.zst`
- Estrazione di `.7z` e `.rar`
- Creazione di `.7z` e `.rar` tramite tool esterni (`7z` e `rar`)
- Elenco del contenuto di un archivio
- Esclusione di file e cartelle tramite glob, ripetibile
- Scrittura atomica: l'archivio viene completato in un file `.part` e rinominato solo a fine operazione
- Protezione da path traversal (zip slip): i percorsi che escono dalla destinazione vengono rifiutati
- Nessuna sovrascrittura di file esistenti senza `-f`
- Esclusione automatica dell'archivio in costruzione, se si trova tra gli input
- Directory vuote e file a zero byte preservati

## Installazione

### Dalla pagina Releases

Scarica il binario per il tuo sistema dalla pagina [Releases](https://github.com/mariosabetta/zipper/releases), poi verifica l'integrità con `SHA256SUMS.txt`:

```bash
sha256sum -c SHA256SUMS.txt --ignore-missing
```

Su Linux e macOS rendi il file eseguibile:

```bash
chmod +x zipper-linux-amd64
mv zipper-linux-amd64 ~/.local/bin/zipper
```

### Da sorgente

Richiede Go 1.22 o successivo.

```bash
git clone https://github.com/mariosabetta/zipper.git
cd zipper
go build -o zipper .
```

Per Windows, da PowerShell o Git Bash:

```bash
go build -o zipper.exe .
```

## Utilizzo

```
zipper create  [-v] [-f] [-x glob]... <archivio> <file_o_cartelle...>
zipper extract [-v] [-f] [-C cartella] <archivio>
zipper list    <archivio>
zipper version
zipper help
```

Le opzioni vanno indicate prima degli argomenti. Alias brevi: `c`, `x`, `l`.

### Opzioni

| Opzione | Descrizione |
|---------|-------------|
| `-v` | Output dettagliato: mostra i file aggiunti, estratti ed esclusi |
| `-f` | Sovrascrive archivi e file esistenti |
| `-x glob` | Esclude i file che corrispondono al pattern (ripetibile) |
| `-C cartella` | Cartella di destinazione per `extract` (default: cartella corrente) |

### Esempi

```bash
# Creare un archivio escludendo log e repository git
zipper create -v -x "*.log" -x ".git" backup.tar.gz ./progetto

# Creare un archivio .tar.zst
zipper create backup.tar.zst ./progetto

# Creare un .7z (richiede 7z nel PATH)
zipper create backup.7z ./progetto

# Elencare il contenuto
zipper list backup.tar.gz

# Estrarre in una cartella dedicata, sovrascrivendo i file esistenti
zipper extract -f -C ./ripristino backup.tar.gz
```

## Test

Unit test:

```bash
go test ./...
```

Test end-to-end (richiede Bash; su Windows usa Git Bash o WSL):

```bash
chmod +x make_testdata.sh run_tests.sh
./run_tests.sh
```

Lo script genera i dati di test in `test-data/` e riporta PASS, FAIL o SKIP per ogni verifica.

## Build e release

Le release vengono create automaticamente quando viene pubblicato un tag `v*`:

```bash
git tag v0.2.0
git push origin v0.2.0
```

La pipeline compila binari per Linux (amd64, arm64), Windows (amd64) e macOS (amd64, arm64), ed esegue i test prima della build. Ogni release include il file `SHA256SUMS.txt`.

## Struttura del progetto

```
zipper/
├── main.go                       # CLI e parsing dei comandi
├── archive.go                    # Creazione, estrazione e lista (zip, tar, tar.gz, tar.zst)
├── formats_ext.go                # Supporto 7z e rar
├── archive_test.go               # Unit test
├── make_testdata.sh              # Generatore di dati di test
├── run_tests.sh                  # Test end-to-end
├── go.mod
└── .github/workflows/
    ├── ci.yml                    # Test su Linux e Windows
    └── release.yml               # Build e pubblicazione release
```

## Limiti noti

- La creazione di `.7z` richiede `7z` (o `7zz`) nel PATH. La creazione di `.rar` richiede il binario `rar` di WinRAR, che è proprietario e non può essere incluso.
- Estrazione di `.7z` e `.rar` e tutti gli altri formati funzionano senza tool esterni.
- I link simbolici non vengono archiviati né estratti.
- Gli archivi non sono cifrati e i `.rar` protetti da password non sono supportati.

## Contribuire

Apri una issue o una pull request. Prima di inviare una PR esegui `go vet ./...` e `go test ./...`.
