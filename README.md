# gradeavg-cli

Weighted grade averages for CSV rosters. The command joins a CSV file with a JSON weights file and prints one average per student.

## Behavior

- The first CSV row is a header; the first column must be named `student`.
- Every other header is a score column.
- Weights are loaded from a JSON object such as `{"quiz": 0.3, "exam": 0.7}`.
- Averages are normalized by the sum of weights, so weights do not need to total exactly 1.
- Output is CSV with a `student,average` header and two decimal places.

## Usage

```sh
go install github.com/onyburrous/gradeavg-cli@latest
gradeavg grades.csv --weights weights.json
```

`grades.csv`:

```csv
student,quiz,exam
ada,80,90
```

`weights.json`:

```json
{"quiz": 1, "exam": 3}
```

Output:

```csv
student,average
ada,87.50
```

## Edge cases

- Scores must be numbers between 0 and 100.
- Every weight name must match a score column.
- Empty CSV files, duplicate score columns, and missing weights are rejected.
- The command expects exactly one positional CSV path.

## Tests

```sh
go test ./...
```
