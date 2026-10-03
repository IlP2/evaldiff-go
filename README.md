# evaldiff-go

`evaldiff-go` compares two evaluation run exports and reports cases whose score moved past a threshold. It was built for small offline eval loops where the output is a pair of JSON files rather than a hosted dashboard.

## Context

- Each run is a JSON object with `run_id` and `cases`.
- A case carries `id`, `passed`, and `score`.
- Both runs must contain the same case IDs; the tool rejects mismatched sets instead of guessing.

## Behaviour

- `--threshold` defaults to `0.02`.
- A pass-to-fail transition is always a regression.
- A fail-to-pass transition is always an improvement.
- Otherwise a score change at or beyond the threshold is classified by direction.
- Output follows the case order from the new run.
- Exit status is `1` when regressions are present, `0` otherwise, and `2` for input errors.

## Usage

```sh
go run . base.json new.json --threshold 0.02
```

```json
{
  "run_id": "base-2024-06",
  "cases": [
    {"id": "ssh-config-parse", "passed": true, "score": 0.91},
    {"id": "ssh-key-permissions", "passed": false, "score": 0.44}
  ]
}
```

## Caveats

- Scores are not clamped; the tool only compares them.
- Missing or duplicate case IDs abort the comparison.
- The report is plain text, intended for terminal review or CI logs.

## Tests

```sh
go test ./...
```
