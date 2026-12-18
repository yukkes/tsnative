package spec

import (
	"encoding/csv"
	"fmt"
	"io"
)

// Coverage joins the catalog with headerless ID/status TSV results for one mode.
func Coverage(catalog, results io.Reader) (map[string]string, error) {
	read := func(r io.Reader, n int) ([][]string, error) {
		c := csv.NewReader(r)
		c.Comma = '\t'
		c.FieldsPerRecord = n
		return c.ReadAll()
	}
	ids, e := read(catalog, 3)
	if e != nil {
		return nil, e
	}
	if len(ids) == 0 || ids[0][0] != "id" {
		return nil, fmt.Errorf("missing catalog header")
	}
	m := map[string]string{}
	for _, row := range ids[1:] {
		if m[row[0]] != "" {
			return nil, fmt.Errorf("duplicate ID %q", row[0])
		}
		m[row[0]] = "pending"
	}
	rows, e := read(results, 2)
	if e != nil {
		return nil, e
	}
	for _, row := range rows {
		id, status := row[0], row[1]
		if m[id] != "pending" {
			return nil, fmt.Errorf("unknown or duplicate result %q", id)
		}
		switch status {
		case "pass", "fail", "unsupported", "timeout", "skip":
			m[id] = status
		default:
			return nil, fmt.Errorf("invalid result for %s: %q", id, status)
		}
	}
	return m, nil
}
