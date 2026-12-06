package dbtool

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
)

func readRepoFile(root, name string) ([]byte, error) {
	path := filepath.Join(root, name)
	value, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return value, nil
}

func rowsToMaps(rows pgx.Rows) ([]map[string]any, error) {
	fields := rows.FieldDescriptions()
	names := make([]string, len(fields))
	for i, field := range fields {
		names[i] = string(field.Name)
	}
	result := make([]map[string]any, 0)
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, err
		}
		row := make(map[string]any, len(names))
		for i, name := range names {
			row[name] = normalizeJSONValue(values[i])
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func normalizeJSONValue(value any) any {
	switch typed := value.(type) {
	case []byte:
		if json.Valid(typed) {
			var decoded any
			if json.Unmarshal(typed, &decoded) == nil {
				return decoded
			}
		}
		return string(typed)
	case []any:
		for i := range typed {
			typed[i] = normalizeJSONValue(typed[i])
		}
	case map[string]any:
		for key, child := range typed {
			typed[key] = normalizeJSONValue(child)
		}
	}
	return value
}

func writeJSON(writer interface {
	Write([]byte) (int, error)
}, value any) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}
