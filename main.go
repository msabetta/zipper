package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

// Valorizzata in fase di build con -ldflags "-X main.version=v0.2.0"
var version = "dev"

// multiFlag consente di ripetere un flag (es. -x a -x b).
type multiFlag []string

func (m *multiFlag) String() string     { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error { *m = append(*m, v); return nil }

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "create", "c":
		err = cmdCreate(os.Args[2:])
	case "extract", "x":
		err = cmdExtract(os.Args[2:])
	case "list", "l":
		err = cmdList(os.Args[2:])
	case "version", "-V", "--version":
		fmt.Println("zipper", version)
		return
	case "help", "-h", "--help":
		usage()
		return
	default:
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "errore:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `zipper %s

Uso:
  zipper create  [-v] [-f] [-x glob]... <archivio> <file_o_cartelle...>
  zipper extract [-v] [-f] [-C cartella] <archivio>
  zipper list    <archivio>
  zipper version

Formati: .zip, .tar, .tar.gz (.tgz)
Le opzioni vanno indicate prima degli argomenti.
`, version)
}

func bindCommon(fset *flag.FlagSet, o *options) {
	fset.BoolVar(&o.verbose, "v", false, "output dettagliato")
	fset.BoolVar(&o.force, "f", false, "sovrascrive i file esistenti")
}

func cmdCreate(args []string) error {
	var o options
	fset := flag.NewFlagSet("create", flag.ContinueOnError)
	bindCommon(fset, &o)
	fset.Var(&o.excludes, "x", "esclude file/cartelle che corrispondono al glob (ripetibile)")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() < 2 {
		return errors.New("uso: zipper create [-v] [-f] [-x glob] <archivio> <input...>")
	}
	return createArchive(fset.Arg(0), fset.Args()[1:], o)
}

func cmdExtract(args []string) error {
	var o options
	dest := "."
	fset := flag.NewFlagSet("extract", flag.ContinueOnError)
	bindCommon(fset, &o)
	fset.StringVar(&dest, "C", ".", "cartella di destinazione")
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() != 1 {
		return errors.New("uso: zipper extract [-v] [-f] [-C cartella] <archivio>")
	}
	return extractArchive(fset.Arg(0), dest, o)
}

func cmdList(args []string) error {
	fset := flag.NewFlagSet("list", flag.ContinueOnError)
	if err := fset.Parse(args); err != nil {
		return err
	}
	if fset.NArg() != 1 {
		return errors.New("uso: zipper list <archivio>")
	}
	return listArchive(fset.Arg(0))
}