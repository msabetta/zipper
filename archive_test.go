package main

import (
	"os"
	"path/filepath"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// makeTree crea: <root>/src/{a.txt, sub/b.txt, skip.log}
func makeTree(t *testing.T) (root, src string) {
	t.Helper()
	root = t.TempDir()
	src = filepath.Join(root, "src")
	must(t, os.MkdirAll(filepath.Join(src, "sub"), 0o755))
	must(t, os.WriteFile(filepath.Join(src, "a.txt"), []byte("ciao"), 0o644))
	must(t, os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("mondo"), 0o644))
	must(t, os.WriteFile(filepath.Join(src, "skip.log"), []byte("x"), 0o644))
	return root, src
}

func TestRoundTrip(t *testing.T) {
	for _, ext := range []string{".zip", ".tar", ".tar.gz"} {
		t.Run(ext, func(t *testing.T) {
			root, src := makeTree(t)
			archive := filepath.Join(root, "out"+ext)

			must(t, createArchive(archive, []string{src}, options{excludes: []string{"*.log"}}))

			dest := filepath.Join(root, "dest")
			must(t, extractArchive(archive, dest, options{}))

			got, err := os.ReadFile(filepath.Join(dest, archiveName(src), "sub", "b.txt"))
			must(t, err)
			if string(got) != "mondo" {
				t.Fatalf("contenuto errato: %q", got)
			}
			if _, err := os.Stat(filepath.Join(dest, archiveName(src), "skip.log")); !os.IsNotExist(err) {
				t.Errorf("skip.log doveva essere escluso")
			}
			if _, err := os.Stat(archive + ".part"); !os.IsNotExist(err) {
				t.Errorf("file .part residuo")
			}
		})
	}
}

func TestCreateRefusesOverwriteWithoutForce(t *testing.T) {
	root, src := makeTree(t)
	archive := filepath.Join(root, "out.zip")
	must(t, os.WriteFile(archive, []byte("esistente"), 0o644))

	if err := createArchive(archive, []string{src}, options{}); err == nil {
		t.Fatal("atteso errore senza -f")
	}
	must(t, createArchive(archive, []string{src}, options{force: true}))
}

func TestExtractRefusesOverwriteWithoutForce(t *testing.T) {
	root, src := makeTree(t)
	archive := filepath.Join(root, "out.tar.gz")
	must(t, createArchive(archive, []string{src}, options{}))

	dest := filepath.Join(root, "dest")
	must(t, extractArchive(archive, dest, options{}))
	if err := extractArchive(archive, dest, options{}); err == nil {
		t.Fatal("atteso errore di sovrascrittura senza -f")
	}
	must(t, extractArchive(archive, dest, options{force: true}))
}

func TestSafePath(t *testing.T) {
	dest := t.TempDir()
	bad := []string{"../evil", "a/../../evil", "/etc/passwd"}
	for _, name := range bad {
		if _, err := safePath(dest, name); err == nil {
			t.Errorf("%q doveva essere rifiutato", name)
		}
	}
	if _, err := safePath(dest, "a/b.txt"); err != nil {
		t.Errorf("percorso valido rifiutato: %v", err)
	}
}

func TestArchiveNameStripsAbsolute(t *testing.T) {
	if got := archiveName("/tmp/x/../y"); got != "tmp/y" {
		t.Errorf("archiveName = %q", got)
	}
}