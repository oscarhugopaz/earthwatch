// Command earthwatch is the v0 runner for Earthwatch YAML files.
//
// It is intentionally small: the real command will live in earth-cli as
// `earth watch`, and the hosted runtime will use the same spec.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/oscarhugopaz/earthwatch/internal/runner"
	"github.com/oscarhugopaz/earthwatch/internal/spec"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "earthwatch: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage(os.Stderr)
		return errors.New("command required")
	}
	switch args[0] {
	case "apply":
		return apply(args[1:])
	case "validate":
		return validate(args[1:])
	case "version", "--version", "-v":
		fmt.Printf("earthwatch v%s\n", version)
		return nil
	case "help", "--help", "-h":
		usage(os.Stdout)
		return nil
	default:
		usage(os.Stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func apply(args []string) error {
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	file := fs.String("f", "", "watch YAML file")
	out := fs.String("o", "data", "output directory")
	dryRun := fs.Bool("dry-run", false, "pass --dry-run to earth observe")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: earthwatch apply [-f watch.yaml] [watch.yaml]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	path := *file
	if path == "" && fs.NArg() > 0 {
		path = fs.Arg(0)
	}
	if path == "" {
		return errors.New("provide a watch file: earthwatch apply -f examples/vineyard.yaml")
	}

	watch, err := spec.Load(path)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	fmt.Fprintf(os.Stderr, "applying %s\n", path)
	snapshot, outPath, err := runner.Run(ctx, watch, runner.Options{
		EarthBin: os.Getenv("EARTH_BIN"),
		OutDir:   *out,
		DryRun:   *dryRun,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
	})
	if err != nil {
		return err
	}
	runner.PrintSummary(os.Stdout, snapshot, outPath)
	return nil
}

func validate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	file := fs.String("f", "", "watch YAML file")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: earthwatch validate [-f watch.yaml] [watch.yaml]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	path := *file
	if path == "" && fs.NArg() > 0 {
		path = fs.Arg(0)
	}
	if path == "" {
		return errors.New("provide a watch file: earthwatch validate -f examples/vineyard.yaml")
	}
	watch, err := spec.Load(path)
	if err != nil {
		return err
	}
	fmt.Printf("ok %s · %d metrics · %s\n", watch.Metadata.Name, len(watch.Spec.Metrics), path)
	return nil
}

func usage(w *os.File) {
	fmt.Fprint(w, "earthwatch — ephemeral Earth observation, defined as code\n\n"+
		"Usage:\n"+
		"  earthwatch apply [-f watch.yaml] [watch.yaml]    run every metric and write a snapshot\n"+
		"  earthwatch validate [-f watch.yaml] [watch.yaml] validate the spec\n"+
		"  earthwatch version\n"+
		"  earthwatch help\n\n"+
		"The v0 runner calls the earth CLI. The real command will live in earth-cli as\n"+
		"`earth watch`.\n")
}
