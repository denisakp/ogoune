package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/denisakp/ogoune/internal/platform/bootstrap"
	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/internal/service"
)

// rekeyExit codes (contracts/rekey-cli.md).
const (
	rekeyOK         = 0
	rekeyIncomplete = 1 // failures, conflicts to re-run, or leftovers in --verify
	rekeyUsage      = 2
)

// parseRekeyArgs maps the command line to a mode.
func parseRekeyArgs(args []string, errOut io.Writer) (service.RekeyMode, error) {
	fs := flag.NewFlagSet("rekey", flag.ContinueOnError)
	fs.SetOutput(errOut)
	dry := fs.Bool("dry-run", false, "count what would be converted, write nothing")
	verify := fs.Bool("verify", false, "exit 1 if any value is not under the current key or is unreadable")
	if err := fs.Parse(args); err != nil {
		return 0, err
	}
	if fs.NArg() > 0 {
		return 0, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	switch {
	case *dry && *verify:
		return 0, errors.New("--dry-run and --verify are mutually exclusive")
	case *dry:
		return service.RekeyDryRun, nil
	case *verify:
		return service.RekeyVerify, nil
	}
	return service.RekeyMigrate, nil
}

// printRekeyReport writes the human report. It never prints a value or a key.
func printRekeyReport(w io.Writer, mode service.RekeyMode, rep service.RekeyReport) {
	verb := "converted"
	switch mode {
	case service.RekeyDryRun:
		verb = "would convert"
	case service.RekeyVerify:
		verb = "not under the current key"
	}
	fmt.Fprintf(w, "current key id: %s\n", rep.CurrentKeyID)
	n := rep.Converted
	if mode == service.RekeyVerify {
		n = rep.Leftover
	}
	fmt.Fprintf(w, "%s: %d | already current: %d | empty: %d | changed concurrently (re-run): %d | failed: %d\n",
		verb, n, rep.AlreadyOK, rep.Empty, rep.Conflicts, len(rep.Failed))
	for _, t := range rep.PerTarget {
		tn := t.Converted
		if mode == service.RekeyVerify {
			tn = t.Leftover
		}
		fmt.Fprintf(w, "  %s: %s %d | already current %d | empty %d | changed concurrently %d | failed %d\n",
			t.Target, verb, tn, t.AlreadyOK, t.Empty, t.Conflicts, t.Failed)
	}
	for _, f := range rep.Failed {
		fmt.Fprintf(w, "  FAILED %s id=%s: %s\n", f.Target, f.ID, f.Reason)
	}
	if mode == service.RekeyVerify && rep.ExitCode() == 0 {
		fmt.Fprintln(w, "OK: no value remains under an old key.")
	}
	fmt.Fprintln(w, "Reminder: before removing APP_SECRET_KEY, pin ERASURE_FINGERPRINT_KEY to its value (or store fingerprint_key in Vault), or erased people stop being recognised.")
}

// runRekeyWith is the testable core: no process-level side effects.
func runRekeyWith(ctx context.Context, mode service.RekeyMode, repo port.RekeyRepository, out io.Writer) int {
	rep, err := service.NewRekeyService(repo).Run(ctx, mode)
	if err != nil {
		fmt.Fprintf(out, "rekey aborted: %v\n(re-run `ogoune rekey` to resume; nothing is lost)\n", err)
		return rekeyIncomplete
	}
	printRekeyReport(out, mode, rep)
	return rep.ExitCode()
}

// runRekey is the `ogoune rekey` entry point: loads the normal configuration
// and database, never starts the HTTP server or the scheduler.
func runRekey(args []string) int {
	mode, err := parseRekeyArgs(args, os.Stderr)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "usage: ogoune rekey [--dry-run | --verify]:", err)
		}
		return rekeyUsage
	}
	app := &bootstrap.App{}
	bootstrap.InitConfig(app)
	bootstrap.InitDatabase(app)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return runRekeyWith(ctx, mode, app.RekeyRepo, os.Stdout)
}
