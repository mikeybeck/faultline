package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/mikey/faultline/internal/app"
	"github.com/mikey/faultline/internal/config"
	"github.com/mikey/faultline/internal/demo"
	"github.com/mikey/faultline/internal/version"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed all:extension
var extensionFS embed.FS

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "demo" || args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		if args[0] == "demo" {
			if err := runDemo(args[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "faultline: %v\n", err)
				os.Exit(1)
			}
			return
		}
		printUsage()
		return
	}

	flag.Usage = printUsage
	useTUI := flag.Bool("tui", false, "run the terminal UI instead of the desktop app")
	configPath := flag.String("config", "", "path to faultline.yaml (default: last project, or search cwd for --tui)")
	fromStart := flag.Bool("from-start", true, "ingest existing log content, then follow new lines")
	tailOnly := flag.Bool("tail", false, "follow new lines only; skip content already in the file")
	flag.Parse()

	ingestFromStart := *fromStart && !*tailOnly

	if *useTUI {
		if err := runTUI(*configPath, ingestFromStart); err != nil {
			fmt.Fprintf(os.Stderr, "faultline: %v\n", err)
			os.Exit(1)
		}
		return
	}

	gui := NewApp(*configPath, ingestFromStart)
	gui.InstallExtension(extensionFS)
	opts := &options.App{
		Title:     "Faultline " + version.Version,
		Width:     1200,
		Height:    800,
		MinWidth:  860,
		MinHeight: 560,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 18, G: 20, B: 26, A: 255},
		OnStartup:        gui.startup,
		OnShutdown:       gui.shutdown,
		Bind: []interface{}{
			gui,
		},
		Linux: &linux.Options{
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
		},
		Mac: &mac.Options{
			About: &mac.AboutInfo{
				Title:   "Faultline",
				Message: "Local error inbox",
			},
		},
	}
	err := wails.Run(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "faultline: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Usage: faultline [flags]\n")
	fmt.Fprintf(os.Stderr, "       faultline demo [--tui] [--dir PATH]\n\n")
	fmt.Fprintf(os.Stderr, "Local error inbox for any log file.\n\n")
	fmt.Fprintf(os.Stderr, "  demo   Create an intentional-fail sample project and open it\n\n")
	flag.PrintDefaults()
}

func runDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	useTUI := fs.Bool("tui", false, "run the terminal UI")
	dir := fs.String("dir", "", "demo project directory (default: temp dir)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	project, cfgPath, err := demo.Materialize(*dir)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "faultline demo → %s\n", project)
	if *useTUI || shouldForceTUI() {
		return runTUI(cfgPath, true)
	}
	// Re-exec into desktop with --config so Wails path stays simple.
	exe, err := os.Executable()
	if err != nil {
		return runTUI(cfgPath, true)
	}
	attr := &os.ProcAttr{
		Files: []*os.File{os.Stdin, os.Stdout, os.Stderr},
		Env:   os.Environ(),
	}
	proc, err := os.StartProcess(exe, []string{exe, "--config", cfgPath}, attr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "desktop launch failed (%v); falling back to TUI\n", err)
		return runTUI(cfgPath, true)
	}
	state, err := proc.Wait()
	if err != nil {
		return err
	}
	if !state.Success() {
		os.Exit(state.ExitCode())
	}
	return nil
}

func shouldForceTUI() bool {
	// Cross-compiled or headless CI: prefer TUI when DISPLAY/wayland missing on Linux.
	if runtime.GOOS != "linux" {
		return false
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return true
	}
	return false
}

func runTUI(configPath string, fromStart bool) error {
	path := configPath
	if path == "" {
		found, err := config.Find("")
		if err != nil {
			return fmt.Errorf("%w\n\nCopy faultline.example.yaml to faultline.yaml and adjust paths, or run without --tui to use the desktop app.", err)
		}
		path = found
	}
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.Run(ctx, cfg, fromStart)
}
