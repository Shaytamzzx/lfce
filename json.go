package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// checkJSON validates JSON syntax and catches duplicate keys,
// which most parsers silently accept by keeping the last value.
func checkJSON(data []byte) []string {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var findings []string
	if err := readJSONValue(dec, data, "$", &findings); err != nil {
		return append(findings, jsonErrorFinding(data, err))
	}

	// Anything after the first complete value is an error.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		line, _ := lineCol(data, int(dec.InputOffset()))
		findings = append(findings, fmt.Sprintf(
			"%d# %s\n   unexpected data after the end of the JSON value",
			line, lineText(data, line)))
	}

	return findings
}

func readJSONValue(dec *json.Decoder, data []byte, path string, findings *[]string) error {
	token, err := dec.Token()
	if err != nil {
		return err
	}

	delim, isDelim := token.(json.Delim)
	if !isDelim {
		return nil // string, number, bool, or null
	}

	switch delim {
	case '{':
		seen := map[string]int{}
		for dec.More() {
			keyToken, err := dec.Token()
			if err != nil {
				return err
			}
			key, _ := keyToken.(string)
			line, _ := lineCol(data, int(dec.InputOffset()))

			if firstLine, dup := seen[key]; dup {
				*findings = append(*findings, fmt.Sprintf(
					"%d# %s\n   duplicate key %q in %s (first defined on line %d)\n   suggestion: remove one of them; most parsers keep only the last value",
					line, lineText(data, line), key, path, firstLine))
			} else {
				seen[key] = line
			}

			if err := readJSONValue(dec, data, path+"."+key, findings); err != nil {
				return err
			}
		}
		_, err := dec.Token() // closing }
		return err

	case '[':
		index := 0
		for dec.More() {
			if err := readJSONValue(dec, data,
				fmt.Sprintf("%s[%d]", path, index), findings); err != nil {
				return err
			}
			index++
		}
		_, err := dec.Token() // closing ]
		return err
	}

	return nil
}

func jsonErrorFinding(data []byte, err error) string {
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		line, col := lineCol(data, int(syntaxErr.Offset))
		return fmt.Sprintf("%d# %s\n   invalid JSON at column %d: %s",
			line, lineText(data, line), col, syntaxErr.Error())
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		line := strings.Count(string(data), "\n") + 1
		return fmt.Sprintf("%d# %s\n   unexpected end of file: the JSON value is not closed",
			line, lineText(data, line))
	}
	return fmt.Sprintf("1# %s\n   invalid JSON: %s", lineText(data, 1), err)
}

func lineCol(data []byte, offset int) (line, col int) {
	if offset > len(data) {
		offset = len(data)
	}
	line = 1
	col = 1
	for _, b := range data[:offset] {
		if b == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

func lineText(data []byte, line int) string {
	lines := strings.Split(string(data), "\n")
	if line < 1 || line > len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[line-1])
}
