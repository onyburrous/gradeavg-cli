package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

const usageText = `gradeavg computes weighted grade averages from CSV rows.

Usage:
  gradeavg grades.csv --weights weights.json

The CSV file needs a student column followed by score columns. The weights
file is a JSON object that maps score column names to positive weights.
`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, usageText)
		return nil
	}
	weightsPath, gradesPath, err := parseArgs(args)
	if err != nil {
		fmt.Fprint(stderr, usageText)
		return err
	}
	weights, err := LoadWeights(weightsPath)
	if err != nil {
		return err
	}
	rows, err := LoadGrades(gradesPath, weights)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(stdout)
	if err := writer.Write([]string{"student", "average"}); err != nil {
		return err
	}
	for _, row := range rows {
		average, err := weights.Average(row.Scores)
		if err != nil {
			return fmt.Errorf("%s: %w", row.Student, err)
		}
		if err := writer.Write([]string{row.Student, fmt.Sprintf("%.2f", average)}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func parseArgs(args []string) (string, string, error) {
	var weightsPath string
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--weights" || arg == "-weights":
			if i+1 >= len(args) {
				return "", "", fmt.Errorf("--weights requires a value")
			}
			weightsPath = args[i+1]
			i++
		case strings.HasPrefix(arg, "--weights="):
			weightsPath = strings.TrimPrefix(arg, "--weights=")
		case strings.HasPrefix(arg, "-weights="):
			weightsPath = strings.TrimPrefix(arg, "-weights=")
		default:
			positional = append(positional, arg)
		}
	}
	if weightsPath == "" {
		return "", "", fmt.Errorf("missing required --weights flag")
	}
	if len(positional) != 1 {
		return "", "", fmt.Errorf("expected exactly one grades CSV path")
	}
	return weightsPath, positional[0], nil
}
