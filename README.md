# dirwatch-cli

`dirwatch-cli` watches a directory tree and reports file changes after a quiet period. It targets RPC endpoint definition trees where editors write several temporary files during one save.

## Motivation

Most endpoint bundles are small enough that a polling scan is cheaper than a platform-specific notification dependency. The watcher keeps the implementation in the Go standard library and makes the sampling interval explicit.

## Behaviour

- Recursively snapshots regular files under the root path.
- Emits `created`, `modified`, and `removed` events as tab-free text lines.
- Compares size and modification time, not file contents.
- Coalesces repeated events for the same path during the debounce window.
- Preserves `created` when a file is modified again before the first flush.
- Sorts a flush by path so output is deterministic.
- Stops on SIGINT or SIGTERM.

## Usage

```sh
go run . src/ --debounce 200ms --interval 100ms
```

Example output:

```text
2024-03-02T01:02:03Z created rpc/health.proto
2024-03-02T01:02:03Z modified rpc/health.proto
```

The first scan establishes a baseline and emits no events. The `--debounce` flag accepts any Go duration; zero flushes on the next poll. The `--interval` flag controls the polling cadence.

## Limits

- Polling can miss changes that happen and revert between scans.
- Only metadata is compared; same-size writes within the filesystem timestamp resolution may be missed.
- Symbolic links are reported as entries, not followed as directories.
- There is no ignore file or event history on disk.

## Tests

```sh
go test ./...
```
