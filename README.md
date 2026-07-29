# jcanon-cli

Small Go CLI that rewrites JSON with sorted object keys and normalized numbers.
Built for diff-friendly config files, fixtures, and pre-commit checks.

## Behavior

- Object keys are sorted lexicographically at every depth.
- Arrays keep their original order.
- Numbers become exact shortest decimal forms: `1.2300` -> `1.23`, `1e3` -> `1000`.
- `-0` collapses to `0`.
- Strings and booleans pass through with standard JSON escaping.
- Duplicate object keys follow `encoding/json`: the last value wins.
- Trailing JSON values are rejected.

## Usage

```sh
go build -o jcanon .
./jcanon in.json --out out.json
./jcanon - < in.json
```

`--out` is optional; without it the canonical form goes to stdout.
The command appends one newline after the JSON value.

## Hook use

A pre-commit hook can keep checked-in JSON stable:

```sh
for f in $(git diff --cached --name-only -- '*.json'); do
  ./jcanon "$f" --out "$f"
done
```

## Limits

- Input must be one complete JSON value; streams and comments are not supported.
- Very large numbers are kept as exact decimals via `math/big`.
- Object key order follows Unicode code point order from Go string comparison.
- This is not RFC 8785/JCS; it is a local canonical form for readable diffs.

## Tests

```sh
go test ./...
```
