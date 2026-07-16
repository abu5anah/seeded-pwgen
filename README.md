# seeded-pwgen

Seeded password generator for repeatable fixtures, demos, and test data. Same flags and seed give the same output.

## Quick start

```
go install github.com/abu5anah/seeded-pwgen@latest
pwgen --length 20 --seed 3
```

Example output:

```
V9qK2mN4xR7tB1wY8cL3
```

Generate several passwords in one run:

```
pwgen --length 16 --seed 42 --count 3
```

## Flags

| Flag | Default | Notes |
| --- | --- | --- |
| `--length` | `20` | Password length, 1..256 |
| `--seed` | `0` | int64 seed; output is deterministic |
| `--charset` | letters and digits | Characters used for generation |
| `--count` | `1` | Number of passwords, 1..1000 |
| `--serve` | empty | HTTP listen address, e.g. `:8080` |

The default charset avoids visually similar characters such as `l`, `1`, `O`, and `0`.

## HTTP mode

```
pwgen --serve :8080
curl 'http://localhost:8080/generate?length=12&seed=7&count=2'
```

Response:

```
{"passwords":["Qm4vT8xR2pLk","Hs7nW3cY9bDf"],"length":12,"seed":7}
```

`GET /healthz` returns `ok`. Bad query values return HTTP 400 with a JSON error object.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Passwords printed or server started |
| `1` | Invalid flag or generation error |

## Tests

```
go test ./...
```
