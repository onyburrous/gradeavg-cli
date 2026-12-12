package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Weights map[string]float64

func LoadWeights(path string) (Weights, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read weights: %w", err)
	}
	var raw map[string]float64
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse weights: %w", err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("weights file is empty")
	}
	total := 0.0
	for name, weight := range raw {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("weight name cannot be empty")
		}
		if weight <= 0 {
			return nil, fmt.Errorf("weight %q must be positive", name)
		}
		total += weight
	}
	if total <= 0 {
		return nil, fmt.Errorf("weight total must be positive")
	}
	return Weights(raw), nil
}

type GradeRow struct {
	Student string
	Scores  map[string]float64
}

func LoadGrades(path string, weights Weights) ([]GradeRow, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open grades: %w", err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if len(header) < 2 {
		return nil, fmt.Errorf("grades file needs a student column and at least one score column")
	}
	if strings.TrimSpace(strings.ToLower(header[0])) != "student" {
		return nil, fmt.Errorf("first column must be student")
	}
	columns := make(map[string]bool)
	for _, name := range header[1:] {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("score column name cannot be empty")
		}
		if columns[name] {
			return nil, fmt.Errorf("duplicate score column %q", name)
		}
		columns[name] = true
	}
	for name := range weights {
		if !columns[name] {
			return nil, fmt.Errorf("weights name %q is not a score column", name)
		}
	}
	var rows []GradeRow
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read grades row: %w", err)
		}
		if len(record) != len(header) {
			return nil, fmt.Errorf("row %d has %d fields, want %d", len(rows)+2, len(record), len(header))
		}
		student := strings.TrimSpace(record[0])
		if student == "" {
			return nil, fmt.Errorf("row %d has empty student", len(rows)+2)
		}
		scores := make(map[string]float64)
		for i, name := range header[1:] {
			name = strings.TrimSpace(name)
			value, err := strconv.ParseFloat(strings.TrimSpace(record[i+1]), 64)
			if err != nil {
				return nil, fmt.Errorf("row %d column %q: %w", len(rows)+2, name, err)
			}
			if value < 0 || value > 100 {
				return nil, fmt.Errorf("row %d column %q score must be between 0 and 100", len(rows)+2, name)
			}
			scores[name] = value
		}
		rows = append(rows, GradeRow{Student: student, Scores: scores})
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("grades file has no data rows")
	}
	return rows, nil
}

func (weights Weights) Average(scores map[string]float64) (float64, error) {
	total := 0.0
	totalWeight := 0.0
	for name, weight := range weights {
		score, ok := scores[name]
		if !ok {
			return 0, fmt.Errorf("missing score for %q", name)
		}
		total += score * weight
		totalWeight += weight
	}
	if totalWeight == 0 {
		return 0, fmt.Errorf("weight total is zero")
	}
	return total / totalWeight, nil
}
