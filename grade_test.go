package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestLoadWeightsRejectsNonPositive(t *testing.T) {
	dir := t.TempDir()
	path := writeFile(t, dir, "weights.json", `{"quiz":0.5,"exam":0}`)
	if _, err := LoadWeights(path); err == nil {
		t.Fatal("expected non-positive weight to fail")
	}
}

func TestAverageNormalizesWeights(t *testing.T) {
	weights := Weights{"quiz": 1, "exam": 3}
	got, err := weights.Average(map[string]float64{"quiz": 80, "exam": 90})
	if err != nil {
		t.Fatal(err)
	}
	if got != 87.5 {
		t.Fatalf("average = %.2f, want 87.50", got)
	}
}

func TestLoadGradesRejectsMissingWeightColumn(t *testing.T) {
	dir := t.TempDir()
	grades := writeFile(t, dir, "grades.csv", "student,quiz\nada,90\n")
	weights := Weights{"quiz": 1, "exam": 1}
	if _, err := LoadGrades(grades, weights); err == nil {
		t.Fatal("expected missing weight column to fail")
	}
}

func TestLoadGradesRejectsOutOfRangeScore(t *testing.T) {
	dir := t.TempDir()
	grades := writeFile(t, dir, "grades.csv", "student,quiz\nada,101\n")
	weights := Weights{"quiz": 1}
	if _, err := LoadGrades(grades, weights); err == nil {
		t.Fatal("expected score above 100 to fail")
	}
}

func TestRunAcceptsFlagAfterPath(t *testing.T) {
	dir := t.TempDir()
	grades := writeFile(t, dir, "grades.csv", "student,quiz,exam\nada,80,90\n")
	weights := writeFile(t, dir, "weights.json", `{"quiz":1,"exam":3}`)
	var stdout, stderr bytes.Buffer
	if err := run([]string{grades, "--weights", weights}, &stdout, &stderr); err != nil {
		t.Fatalf("run: %v (stderr %s)", err, stderr.String())
	}
	want := "student,average\nada,87.50\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}
