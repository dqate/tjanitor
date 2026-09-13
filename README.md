# tjanitor

`tjanitor` is a small Go utility for bounded cleanup of temporary directories. It scans only the immediate children of a root, compares each child directory's modification time against a TTL, and either reports or removes directories older than that boundary. Files and symlinks are left alone.

The design is intentionally narrow: no recursive search, no pattern language, and no background daemon. The root is treated as a boundary, not as a target.

## Quick start

```
go run . /tmp --ttl 24h --dry-run
```

Example output:

```
root: /tmp
ttl: 24h0m0s
mode: dry-run
matched: 2 kept: 14 removed: 0 failures: 0
candidate: eval-run-1042
candidate: build-cache-8f3
```

Remove eligible directories by dropping `--dry-run`:

```
go run . /tmp --ttl 24h
```

For a local install:

```
go install github.com/dqate/tjanitor@latest
tjanitor /tmp --ttl 12h --dry-run
```

## How it works

1. Resolve and validate the root path.
2. Read the root's immediate entries.
3. Keep files, symlinks, and directories whose age is at or below the TTL.
4. Record directories whose age is above the TTL.
5. In dry-run mode, print candidates and stop.
6. Otherwise remove matched directories with `os.RemoveAll` and report failures.

The TTL boundary is exclusive: a directory exactly at the TTL is kept. Age is based on the directory's own modification time, not on the newest child.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--ttl` | `24h` | Minimum age before a directory is eligible for removal |
| `--dry-run` | `false` | Report candidates without deleting anything |

The root is the first positional argument. The filesystem root `/` is rejected, and the root must be a directory.

## Output

The summary line always reports matched, kept, removed, and failure counts. Dry runs list candidates. Removal runs list removed directory names. Per-entry failures are written to stderr and do not stop the rest of the scan.

## Safety notes

The tool never descends into child directories during discovery. It does not follow symlinks. Removal is limited to direct children that are directories at the time of the second check. A race between scan and removal is handled conservatively: if a directory becomes fresh, it is kept.

## Development

```
go test ./...
go vet ./...
```

Tests create temporary roots and adjust directory timestamps with `os.Chtimes` to exercise dry-run, removal, and guard paths.

## Limitations

There is no config file, no scheduling, and no cross-filesystem coordination. Cleanup is best-effort; callers should treat failures as partial progress. Licensed under MIT.
