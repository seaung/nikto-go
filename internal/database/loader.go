package database

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadTests(dbDir string) ([]*Test, error) {
	testsFile := filepath.Join(dbDir, "db_tests")
	file, err := os.Open(testsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open db_tests: %w", err)
	}
	defer file.Close()

	var tests []*Test
	scanner := bufio.NewScanner(file)
	lineNum := 0
	headerSkipped := false

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if !headerSkipped {
			headerSkipped = true
			continue
		}

		test, err := parseTestLine(line)
		if err != nil {
			fmt.Printf("Warning: failed to parse line %d: %v\n", lineNum, err)
			continue
		}

		tests = append(tests, test)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading db_tests: %w", err)
	}

	return tests, nil
}

func parseTestLine(line string) (*Test, error) {
	parts := strings.Split(line, "\",\"")
	if len(parts) < 12 {
		return nil, fmt.Errorf("invalid test format")
	}

	for i := range parts {
		parts[i] = strings.Trim(parts[i], "\"")
	}

	return &Test{
		ID:        parts[0],
		References: parts[1],
		Tuning:    parts[2],
		URI:       parts[3],
		Method:    parts[4],
		Match1:    parts[5],
		Match1Or:  parts[6],
		Match1And: parts[7],
		Fail1:     parts[8],
		Fail2:     parts[9],
		Summary:   parts[10],
		HTTPData:  parts[11],
		Headers:   "",
	}, nil
}

func LoadDatabase(dbDir, dbName string) ([]string, error) {
	dbFile := filepath.Join(dbDir, dbName)
	file, err := os.Open(dbFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", dbName, err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}

	return lines, scanner.Err()
}

func SearchTests(tests []*Test, query string) []*Test {
	query = strings.ToLower(query)
	var results []*Test

	for _, test := range tests {
		if strings.Contains(strings.ToLower(test.ID), query) ||
			strings.Contains(strings.ToLower(test.Summary), query) ||
			strings.Contains(strings.ToLower(test.URI), query) {
			results = append(results, test)
		}
	}

	return results
}
