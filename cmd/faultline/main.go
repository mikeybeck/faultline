package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/mikey/faultline/internal/app"
	"github.com/mikey/faultline/internal/config"
	"github.com/mikey/faultline/internal/demo"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "demo" {
		if err := runDemo(args[1:]); err != nil {
			fmt.Fprintf(os.Stderr, "faultline: %v\n", err)
			os.Exit(1)
		}
		return
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: faultline [flags]\n")
		fmt.Fprintf(os.Stderr, "       faultline demo [--dir PATH]\n\n")
		fmt.Fprintf(os.Stderr, "Local error inbox for any log file (terminal UI).\n\n")
		flag.PrintDefaults()
	}
	configPath := flag.String("config", "", "path to faultline.yaml (default: search cwd)")
	fromStart := flag.Bool("from-start", true, "ingest existing log content, then follow new lines")
	tailOnly := flag.Bool("tail", false, "follow new lines only; skip content already in the file")
	flag.Parse()

	path := *configPath
	if path == "" {
		found, err := config.Find("")
		if err != nil {
			fmt.Fprintf(os.Stderr, "faultline: %v\n\nCopy faultline.example.yaml to faultline.yaml and adjust paths.\n", err)
			os.Exit(1)
		}
		path = found
	}

	cfg, err := config.Load(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "faultline: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg, *fromStart && !*tailOnly); err != nil {
		fmt.Fprintf(os.Stderr, "faultline: %v\n", err)
		os.Exit(1)
	}
}

func runDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dir := fs.String("dir", "", "demo project directory (default: temp dir)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	project, cfgPath, err := demo.Materialize(*dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "faultline demo → %s\n", project)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.Run(ctx, cfg, true)
}
