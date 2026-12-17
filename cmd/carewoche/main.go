package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/maiktv90/carewoche/internal/agent"
	"github.com/maiktv90/carewoche/internal/checks"
	"github.com/maiktv90/carewoche/internal/history"
	"github.com/maiktv90/carewoche/internal/render"
	"github.com/maiktv90/carewoche/internal/scan"
	"github.com/maiktv90/carewoche/internal/system"
)

const (
	historyRetention = 14 * 24 * time.Hour
	historyRows      = 15
)

const usage = `carewoche: overview of CPU, RAM, storage, cleanup candidates, security and backup.

Commands:
  scan [--json]                   Check everything
  sample                          Record one process sample for the history
  history [--since 24h] [--json]  Summarize the history
  agent install|uninstall|status  Background agent that samples every minute

Output follows the macOS language. CAREWOCHE_LANG=en|de overrides it.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "carewoche:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}
	env, err := system.Local()
	if err != nil {
		return err
	}
	store := history.Store{Dir: env.DataDir(), Retention: historyRetention}

	switch args[0] {
	case "scan":
		flags := flag.NewFlagSet("scan", flag.ContinueOnError)
		asJSON := flags.Bool("json", false, "print JSON")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		report := scan.Run(ctx, env)
		if *asJSON {
			return writeJSON(out, report)
		}
		render.Report(out, report, env.Lang)
		return nil

	case "sample":
		procs, err := checks.ListProcesses(ctx, env)
		if err != nil {
			return err
		}
		return store.Append(history.SampleOf(procs, env.Now()))

	case "history":
		flags := flag.NewFlagSet("history", flag.ContinueOnError)
		since := flags.Duration("since", 24*time.Hour, "time window")
		asJSON := flags.Bool("json", false, "print JSON")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		samples, err := store.Since(env.Now().Add(-*since))
		if err != nil {
			return err
		}
		summaries := history.Summarize(samples)
		if *asJSON {
			return writeJSON(out, summaries)
		}
		render.History(out, summaries, *since, historyRows, env.Lang)
		return nil

	case "agent":
		return runAgent(ctx, env, args[1:], out)
	}
	return fmt.Errorf("unknown command %q\n\n%s", args[0], usage)
}

func runAgent(ctx context.Context, env system.Env, args []string, out io.Writer) error {
	engine, err := os.Executable()
	if err != nil {
		return err
	}
	if engine, err = filepath.EvalSymlinks(engine); err != nil {
		return err
	}
	sampler := agent.Agent{Env: env, UID: os.Getuid(), Engine: engine}
	if len(args) != 1 {
		return fmt.Errorf("agent expects install, uninstall or status")
	}
	switch args[0] {
	case "install":
		if err := sampler.Install(ctx); err != nil {
			return err
		}
		fmt.Fprintf(out, "background agent running: %s\n", sampler.PlistPath())
	case "uninstall":
		if err := sampler.Uninstall(ctx); err != nil {
			return err
		}
		fmt.Fprintln(out, "background agent removed")
	case "status":
		if sampler.Running(ctx) {
			fmt.Fprintln(out, "running")
		} else {
			fmt.Fprintln(out, "not running")
		}
	default:
		return fmt.Errorf("agent expects install, uninstall or status")
	}
	return nil
}

func writeJSON(out io.Writer, v any) error {
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}
