package main

import (
	"sort"
	"time"
)

type Debouncer struct {
	delay   time.Duration
	pending map[string]Event
	last    time.Time
}

func NewDebouncer(delay time.Duration) *Debouncer {
	return &Debouncer{delay: delay, pending: make(map[string]Event)}
}

func (d *Debouncer) Add(ev Event) {
	if old, ok := d.pending[ev.Path]; ok {
		if old.Kind == EventCreated && ev.Kind == EventModified {
			ev.Kind = EventCreated
		}
	}
	d.pending[ev.Path] = ev
	if ev.At.After(d.last) {
		d.last = ev.At
	}
}

func (d *Debouncer) Ready(now time.Time) []Event {
	if len(d.pending) == 0 {
		return nil
	}
	if d.delay > 0 && now.Sub(d.last) < d.delay {
		return nil
	}
	events := make([]Event, 0, len(d.pending))
	for _, ev := range d.pending {
		events = append(events, ev)
	}
	d.pending = make(map[string]Event)
	d.last = time.Time{}
	sort.Slice(events, func(i, j int) bool { return events[i].Path < events[j].Path })
	return events
}
