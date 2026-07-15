package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type config struct {
	root     string
	debounce time.Duration
	interval time.Duration
}

func parseFlags(args []string) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("fwatch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&cfg.root, "root", ".", "directory tree to watch")
	fs.DurationVar(&cfg.debounce, "debounce", 200*time.Millisecond, "quiet period before emitting")
	fs.DurationVar(&cfg.interval, "interval", 100*time.Millisecond, "poll interval")
	var positional []string
	var flagArgs []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagArgs = append(flagArgs, arg)
			name := strings.TrimLeft(arg, "-")
			if strings.Contains(name, "=") {
				continue
			}
			switch name {
			case "root", "debounce", "interval":
				if i+1 < len(args) {
					i++
					flagArgs = append(flagArgs, args[i])
				}
			}
			continue
		}
		positional = append(positional, arg)
	}
	if err := fs.Parse(flagArgs); err != nil {
		return config{}, err
	}
	if len(positional) > 1 {
		return config{}, errors.New("accepts at most one path")
	}
	if len(positional) == 1 {
		cfg.root = positional[0]
	}
	if cfg.debounce < 0 || cfg.interval <= 0 {
		return config{}, errors.New("debounce must be non-negative and interval positive")
	}
	abs, err := filepath.Abs(cfg.root)
	if err != nil {
		return config{}, err
	}
	cfg.root = abs
	info, err := os.Stat(cfg.root)
	if err != nil {
		return config{}, err
	}
	if !info.IsDir() {
		return config{}, fmt.Errorf("%s is not a directory", cfg.root)
	}
	return cfg, nil
}

func run(ctx context.Context, cfg config, out io.Writer) error {
	w, err := NewWatcher(cfg.root, cfg.interval)
	if err != nil {
		return err
	}
	deb := NewDebouncer(cfg.debounce)
	tick := time.NewTicker(cfg.interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			for _, ev := range deb.Ready(time.Now().Add(cfg.debounce)) {
				printEvent(out, ev)
			}
			return nil
		case now := <-tick.C:
			events, err := w.Scan()
			if err != nil {
				return err
			}
			for _, ev := range events {
				deb.Add(ev)
			}
			for _, ev := range deb.Ready(now) {
				printEvent(out, ev)
			}
		}
	}
}

func printEvent(out io.Writer, ev Event) {
	fmt.Fprintf(out, "%s %s %s\n", ev.At.Format(time.RFC3339), ev.Kind, ev.Path)
}

func main() {
	cfg, err := parseFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fwatch:", err)
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, cfg, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "fwatch:", err)
		os.Exit(1)
	}
}
