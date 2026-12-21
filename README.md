# Debian-control-check

A small learning tool that reports missing fields in a Debian `debian/control` file. For thorough checks, use `lintian`.

## Usage

```bash
go run . path/to/debian/control
```

## Test

```bash
go test ./...
```

## Limitations

Checks only that key fields are present, not that their values are valid.
