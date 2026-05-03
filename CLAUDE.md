# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A Go library (`github.com/jj1bdx/adifparser`, Go 1.20) for reading and writing [ADIF](http://www.adif.org/) (Amateur Data Interchange Format) files used in amateur radio logging. This is a fork of the original `Matir/adifparser`. Standalone tools have been moved out to a separate repo (`jj1bdx/goadiftools`); the only `package main` programs that remain here are `adifdedupe/` and `lotwdump/`, kept as small reference clients of the library.

## Common commands

```sh
go build ./...                  # build library + sample commands
go test ./...                   # run all tests
go test -run TestReadRecord     # run a single test
go test -v -run TestHeader      # run a group with verbose output
go build ./adifdedupe           # build the dedupe sample tool
go build ./lotwdump             # build the LOTW download sample tool
```

Tests use real ADIF fixtures in `testdata/`; nothing is mocked. `adifdedupe/test*.adi` are local scratch files (untracked) — do not commit them.

## Architecture

### Parsing model — byte-level state machine, not regex

`adifreader.go` implements a hand-written byte-level scanner in `baseADIFReader.readElement()`. ADIF tokens look like `<fieldname:length:T>value`, where the type indicator and length are optional. The scanner walks one byte at a time, switching on a colon counter (0/1/2) to decide whether the current byte belongs to the name, the length, or the type. The value is then read by exact byte count (`fieldlength`) — *not* by scanning for the next `<` — which is what makes ADIF parsing tolerant of `<` characters appearing inside field values.

Field names are normalized to lowercase and type codes to uppercase via the ASCII-only helpers in `util.go` (`bStrictToLower`, `charToUpper`). These deliberately avoid `strings.ToLower`/`bytes.ToLower` to skip Unicode handling — ADIF tag names are ASCII.

### Reader composition — embedding for dedupe

`dedupeADIFReader` embeds `baseADIFReader` and overrides only `ReadRecord()`, looping on the base reader and skipping any record whose `Fingerprint()` has already been seen. When extending reader behavior, follow this same struct-embedding pattern rather than wrapping with an interface.

`Fingerprint()` (in `adifrecord.go`) is a SHA-256 over a fixed pipe-joined subset: `call | station_callsign | band | freq | mode | qso_date | time_on | time_off`. This set is the de-facto identity of a QSO; changing it changes dedupe semantics across all callers, so treat it as a contract.

### Standard vs. custom fields

`adifdef.go` registers the canonical ADIF fields in a specific order via `addField()` calls in `init()`. Two structures result: `ADIFfieldOrder` (slice, preserves insertion order) and `ADIFfieldInfo` (map, name → metadata). `isStandardADIFField()` is a linear scan of the slice.

`baseADIFRecord.ToString()` relies on this: it emits standard fields in `ADIFfieldOrder` order, then collects everything else as "custom" fields and emits those with keys sorted alphabetically (the alpha-sort on custom keys is intentional — see commit `93eda5b`, it was added so output is deterministic across runs). When adding a new standard field, append it to the appropriate section in `adifdef.go`'s `init()` — do not reorder existing fields, since the output ordering is observable.

### LOTW client — io.Reader that wraps HTTP

`lotwclient.go` exposes `lotwClientImpl` as an `io.Reader` over the ARRL Logbook of the World endpoint. It is designed to be passed directly to `NewADIFReader(client)`. The non-trivial bit in `Read()` is the trailing-tag protection: it scans the buffered chunk for the last `<` and last `>` and, if a `<` appears after the last `>`, truncates the returned slice at that `<` so a partially-received tag is never handed to the parser. The leftover bytes are kept in `c.buf` and prepended on the next read. Preserve this behavior when modifying the client.

### Logging

`log.go` defines a single package-level `*log.Logger` (`adiflog`) writing to stderr with a `adifparser:` prefix. Use it for library-internal diagnostics; do not introduce `fmt.Fprintln(os.Stderr, …)` directly in library code.

## Conventions worth knowing

- Errors are exported as package-level `Err…` sentinels (`ErrInvalidFieldLength`, `ErrNoSuchField`, `ErrOutputStarted`, etc.). New error conditions should follow the same pattern, not ad-hoc `errors.New` at the call site.
- `SetValue` lowercases its key; `GetValue` does not. Callers that build records by hand should pass lowercase names to be safe.
- The README explicitly notes there is no field validation and no type conversion — values round-trip as strings. Don't add silent coercion.
