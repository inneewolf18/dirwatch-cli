package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWatcherDetectsLifecycle(t *testing.T) {
	root := t.TempDir()
	w, err := NewWatcher(root, 10*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if events, err := w.Scan(); err != nil || len(events) != 0 {
		t.Fatalf("prime: %v %v", events, err)
	}
	path := filepath.Join(root, "endpoint.rpc")
	writeFile(t, path, "alpha")
	events, err := w.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != EventCreated || events[0].Path != "endpoint.rpc" {
		t.Fatalf("create events: %+v", events)
	}
	writeFile(t, path, "alpha-beta")
	events, err = w.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != EventModified {
		t.Fatalf("modify events: %+v", events)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	events, err = w.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Kind != EventRemoved {
		t.Fatalf("remove events: %+v", events)
	}
}

func TestDebouncerCoalesces(t *testing.T) {
	d := NewDebouncer(50 * time.Millisecond)
	now := time.Unix(100, 0)
	d.Add(Event{Path: "a", Kind: EventCreated, At: now})
	d.Add(Event{Path: "a", Kind: EventModified, At: now.Add(10 * time.Millisecond)})
	if got := d.Ready(now.Add(20 * time.Millisecond)); len(got) != 0 {
		t.Fatalf("early flush: %+v", got)
	}
	got := d.Ready(now.Add(80 * time.Millisecond))
	if len(got) != 1 || got[0].Kind != EventCreated {
		t.Fatalf("coalesced: %+v", got)
	}
}

func TestParseFlagsRejectsFileRoot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plain.txt")
	writeFile(t, path, "x")
	if _, err := parseFlags([]string{path}); err == nil {
		t.Fatal("expected file root error")
	}
}

func TestPrintEventFormat(t *testing.T) {
	var buf bytes.Buffer
	at := time.Date(2024, 3, 2, 1, 2, 3, 0, time.UTC)
	printEvent(&buf, Event{Path: "src/a.go", Kind: EventModified, At: at})
	want := "2024-03-02T01:02:03Z modified src/a.go\n"
	if buf.String() != want {
		t.Fatalf("got %q want %q", buf.String(), want)
	}
}

func TestRunStopsOnContext(t *testing.T) {
	cfg, err := parseFlags([]string{t.TempDir(), "--debounce", "0s", "--interval", "5ms"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out bytes.Buffer
	if err := run(ctx, cfg, &out); err != nil {
		t.Fatal(err)
	}
}
