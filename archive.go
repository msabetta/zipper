package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type format int

type options struct {
	verbose  bool
	force    bool
	excludes multiFlag
	self     string // percorso assoluto dell'archivio in scrittura, da escludere
	selfPart string // percorso assoluto del file temporaneo .part
}

const (
	fmtZip format = iota
	fmtTar
	fmtTarGz
)

func detectFormat(name string) (format, error) {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return fmtZip, nil
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return fmtTarGz, nil
	case strings.HasSuffix(lower, ".tar"):
		return fmtTar, nil
	}
	return 0, fmt.Errorf("formato non supportato: %s (usa .zip, .tar, .tar.gz)", name)
}

func logf(o options, tmpl string, a ...any) {
	if o.verbose {
		fmt.Fprintf(os.Stderr, tmpl+"\n", a...)
	}
}

// ---------- CREAZIONE ----------

func createArchive(out string, inputs []string, o options) (err error) {
	f, err := detectFormat(out)
	if err != nil {
		return err
	}
	if len(inputs) == 0 {
		return errors.New("nessun file da comprimere")
	}
	if !o.force {
		if _, statErr := os.Lstat(out); statErr == nil {
			return fmt.Errorf("%s esiste già (usa -f per sovrascrivere)", out)
		}
	}

	absOut, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	o.self = absOut + ".part"

	// Scrittura su file temporaneo, rinominato solo a successo completato.
	tmp := out + ".part"
	file, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			file.Close()
			os.Remove(tmp)
			return
		}
		err = os.Rename(tmp, out)
	}()

	bw := bufio.NewWriter(file)
	var w io.Writer = bw
	var gz *gzip.Writer
	if f == fmtTarGz {
		gz = gzip.NewWriter(bw)
		w = gz
	}

	if f == fmtZip {
		err = writeZip(w, inputs, o)
	} else {
		err = writeTar(w, inputs, o)
	}
	if err == nil && gz != nil {
		err = gz.Close()
	}
	if err == nil {
		err = bw.Flush()
	}
	if cerr := file.Close(); cerr != nil && err == nil {
		err = cerr
	}
	return err
}

func writeZip(w io.Writer, inputs []string, o options) error {
	zw := zip.NewWriter(w)
	err := walkInputs(inputs, o, func(p string, info fs.FileInfo) error {
		name := archiveName(p)
		if name == "" {
			return nil
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = name

		if info.IsDir() {
			hdr.Name += "/"
			_, err := zw.CreateHeader(hdr)
			return err
		}
		if !info.Mode().IsRegular() {
			logf(o, "saltato (non regolare): %s", p)
			return nil
		}
		hdr.Method = zip.Deflate
		fw, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		logf(o, "aggiunto %s", p)
		return copyFile(fw, p)
	})
	if err != nil {
		zw.Close()
		return err
	}
	return zw.Close()
}

func writeTar(w io.Writer, inputs []string, o options) error {
	tw := tar.NewWriter(w)
	err := walkInputs(inputs, o, func(p string, info fs.FileInfo) error {
		name := archiveName(p)
		if name == "" {
			return nil
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			logf(o, "saltato (non regolare): %s", p)
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = name
		if info.IsDir() {
			hdr.Name += "/"
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		logf(o, "aggiunto %s", p)
		return copyFile(tw, p)
	})
	if err != nil {
		tw.Close()
		return err
	}
	return tw.Close()
}

func walkInputs(inputs []string, o options, fn func(p string, info fs.FileInfo) error) error {
	for _, in := range inputs {
		err := filepath.Walk(in, func(p string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if excluded(p, o.excludes) {
				logf(o, "escluso: %s", p)
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if abs, _ := filepath.Abs(p); abs == o.self || abs == o.selfPart {
				return nil // non includere l'archivio in costruzione
			}
			return fn(p, info)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// excluded verifica il glob sul nome base o sul percorso completo.
func excluded(p string, patterns []string) bool {
	for _, pat := range patterns {
		if ok, _ := filepath.Match(pat, filepath.Base(p)); ok {
			return true
		}
		if ok, _ := filepath.Match(pat, p); ok {
			return true
		}
	}
	return false
}

// archiveName normalizza il percorso per l'archivio: relativo, con "/" e senza "../" iniziali.
func archiveName(p string) string {
	p = filepath.Clean(p)
	if v := filepath.VolumeName(p); v != "" {
		p = p[len(v):]
	}
	p = filepath.ToSlash(p)
	for {
		switch {
		case strings.HasPrefix(p, "/"):
			p = p[1:]
		case strings.HasPrefix(p, "../"):
			p = p[3:]
		case p == "..":
			p = ""
		default:
			if p == "." {
				return ""
			}
			return p
		}
	}
}

func copyFile(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

// ---------- ESTRAZIONE ----------

func extractArchive(archive, dest string, o options) error {
	f, err := detectFormat(archive)
	if err != nil {
		return err
	}
	absDest, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(absDest, 0o755); err != nil {
		return err
	}

	if f == fmtZip {
		return extractZip(archive, absDest, o)
	}
	tr, cleanup, err := openTar(archive, f)
	if err != nil {
		return err
	}
	defer cleanup()
	return extractTar(tr, absDest, o)
}

// safePath blocca i percorsi che escono dalla destinazione (zip slip).
func safePath(dest, name string) (string, error) {
	n := filepath.FromSlash(name)
	if filepath.VolumeName(n) != "" || filepath.IsAbs(n) {
		return "", fmt.Errorf("percorso assoluto nell'archivio: %s", name)
	}
	clean := filepath.Clean(n)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("percorso fuori dalla destinazione: %s", name)
	}
	return filepath.Join(dest, clean), nil
}

func extractZip(archive, dest string, o options) error {
	zr, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, f := range zr.File {
		target, err := safePath(dest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		err = writeOut(target, rc, f.Mode(), o)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func extractTar(tr *tar.Reader, dest string, o options) error {
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		target, err := safePath(dest, hdr.Name)
		if err != nil {
			return err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := writeOut(target, tr, hdr.FileInfo().Mode(), o); err != nil {
				return err
			}
		default:
			logf(o, "ignorato (tipo %c): %s", hdr.Typeflag, hdr.Name)
		}
	}
}

func writeOut(target string, r io.Reader, mode fs.FileMode, o options) error {
	if _, err := os.Lstat(target); err == nil && !o.force {
		return fmt.Errorf("%s esiste già (usa -f per sovrascrivere)", target)
	}
	perm := mode.Perm()
	if perm == 0 {
		perm = 0o644
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	logf(o, "estratto %s", target)
	return nil
}

// ---------- LISTA ----------

func listArchive(archive string) error {
	f, err := detectFormat(archive)
	if err != nil {
		return err
	}
	if f == fmtZip {
		zr, err := zip.OpenReader(archive)
		if err != nil {
			return err
		}
		defer zr.Close()
		for _, e := range zr.File {
			fmt.Printf("%12d  %s\n", e.UncompressedSize64, e.Name)
		}
		return nil
	}

	tr, cleanup, err := openTar(archive, f)
	if err != nil {
		return err
	}
	defer cleanup()
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Printf("%12d  %s\n", hdr.Size, hdr.Name)
	}
}

// openTar apre un .tar o .tar.gz restituendo il reader e la funzione di chiusura.
func openTar(archive string, f format) (*tar.Reader, func(), error) {
	fh, err := os.Open(archive)
	if err != nil {
		return nil, nil, err
	}
	var r io.Reader = fh
	var gz *gzip.Reader
	if f == fmtTarGz {
		gz, err = gzip.NewReader(fh)
		if err != nil {
			fh.Close()
			return nil, nil, err
		}
		r = gz
	}
	cleanup := func() {
		if gz != nil {
			gz.Close()
		}
		fh.Close()
	}
	return tar.NewReader(r), cleanup, nil
}