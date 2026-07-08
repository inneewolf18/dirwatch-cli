package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type EventKind string

const (
	EventCreated  EventKind = "created"
	EventModified EventKind = "modified"
	EventRemoved  EventKind = "removed"
)

type Event struct {
	Path string
	Kind EventKind
	At   time.Time
}

type fileState struct {
	size    int64
	modTime time.Time
}

type Watcher struct {
	root     string
	interval time.Duration
	prev     map[string]fileState
	now      func() time.Time
}

func NewWatcher(root string, interval time.Duration) (*Watcher, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("watch root %q is not a directory", root)
	}
	return &Watcher{root: root, interval: interval, now: time.Now}, nil
}

func (w *Watcher) Scan() ([]Event, error) {
	current, err := w.snapshot()
	if err != nil {
		return nil, err
	}
	if w.prev == nil {
		w.prev = current
		return nil, nil
	}
	at := w.now()
	var events []Event
	for path, state := range current {
		old, ok := w.prev[path]
		switch {
		case !ok:
			events = append(events, Event{Path: path, Kind: EventCreated, At: at})
		case old.size != state.size || !old.modTime.Equal(state.modTime):
			events = append(events, Event{Path: path, Kind: EventModified, At: at})
		}
	}
	for path := range w.prev {
		if _, ok := current[path]; !ok {
			events = append(events, Event{Path: path, Kind: EventRemoved, At: at})
		}
	}
	w.prev = current
	sort.Slice(events, func(i, j int) bool { return events[i].Path < events[j].Path })
	return events, nil
}

func (w *Watcher) snapshot() (map[string]fileState, error) {
	files := make(map[string]fileState)
	err := filepath.WalkDir(w.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(w.root, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = fileState{size: info.Size(), modTime: info.ModTime()}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
