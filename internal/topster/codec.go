// Package topster implements the .topster file format used by Topsters.org.
//
// A .topster file is produced by the website as:
//
//	JSON.stringify({ [uuid]: { timestamp, data: Chart } })
//	-> UTF-8 bytes -> zlib/deflate (CompressionStream("deflate"))
//	-> decimal byte list ("120,156,...") -> Base64
//
// This package reproduces that encoding and decodes both the current format
// and historical variants without discarding unknown chart fields.
package topster

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	maxCompressedInput = 64 << 20 // 64 MiB
	maxJSONOutput      = 128 << 20
)

// Encode converts a JSON object of stored charts into the .topster text format.
func Encode(chartsJSON []byte) (string, error) {
	trimmed := bytes.TrimSpace(chartsJSON)
	if len(trimmed) == 0 {
		return "", errors.New("charts JSON is empty")
	}
	if !json.Valid(trimmed) {
		return "", errors.New("charts data is not valid JSON")
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil {
		return "", fmt.Errorf("charts data must be a JSON object keyed by chart id: %w", err)
	}
	if len(object) == 0 {
		return "", errors.New("there is no chart to export")
	}

	var compact bytes.Buffer
	if err := json.Compact(&compact, trimmed); err != nil {
		return "", err
	}

	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(compact.Bytes()); err != nil {
		return "", err
	}
	if err := zw.Close(); err != nil {
		return "", err
	}

	// Topsters.org stores the zlib bytes as a comma-separated list of decimal
	// byte values inside a Base64 string. Reproduce that exactly so files
	// exported here can be imported on the website.
	raw := compressed.Bytes()
	var decimal strings.Builder
	decimal.Grow(len(raw) * 4)
	for i, b := range raw {
		if i > 0 {
			decimal.WriteByte(',')
		}
		decimal.WriteString(strconv.Itoa(int(b)))
	}
	return base64.StdEncoding.EncodeToString([]byte(decimal.String())), nil
}

// Decode converts .topster text to normalized, migrated charts JSON.
func Decode(text string) ([]byte, error) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(text, "\ufeff"))
	if trimmed == "" {
		return nil, errors.New("file is empty")
	}

	// Be forgiving of plain JSON files renamed to .topster.
	if json.Valid([]byte(trimmed)) {
		return normalizeAndMigrate([]byte(trimmed))
	}

	decoded, err := decodeBase64(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 data: %w", err)
	}
	if len(decoded) == 0 {
		return nil, errors.New("file is empty")
	}
	if len(decoded) > maxCompressedInput {
		return nil, errors.New("file is too large")
	}

	var jsonBytes []byte

	if looksLikeDecimalList(decoded) {
		compressed, err := parseDecimalBytes(decoded)
		if err != nil {
			return nil, err
		}
		jsonBytes, err = inflate(compressed)
		if err != nil {
			return nil, fmt.Errorf("failed to decompress chart data: %w", err)
		}
	} else {
		// Also accept Base64 of raw zlib bytes, in case a tool exports that.
		jsonBytes, err = inflate(decoded)
		if err != nil {
			if json.Valid(decoded) {
				jsonBytes = decoded
			} else {
				return nil, fmt.Errorf("failed to decompress chart data: %w", err)
			}
		}
	}

	jsonBytes = bytes.TrimSpace(bytes.TrimPrefix(jsonBytes, []byte("\ufeff")))
	if !json.Valid(jsonBytes) {
		return nil, errors.New("chart data is not valid JSON")
	}
	if len(jsonBytes) > maxJSONOutput {
		return nil, errors.New("chart data is too large")
	}
	return normalizeAndMigrate(jsonBytes)
}

// EncodeFile encodes chartsJSON and writes it to path.
func EncodeFile(path string, chartsJSON []byte) error {
	encoded, err := Encode(chartsJSON)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte(encoded), 0o644)
}

// DecodeFile reads a .topster file from path and returns normalized JSON.
func DecodeFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode(string(data))
}

func decodeBase64(text string) ([]byte, error) {
	cleaned := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		default:
			return r
		}
	}, text)

	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}
	var lastErr error
	for _, enc := range encodings {
		if out, err := enc.DecodeString(cleaned); err == nil {
			return out, nil
		} else {
			lastErr = err
		}
	}
	return nil, lastErr
}

func looksLikeDecimalList(data []byte) bool {
	hasDigit := false
	for _, b := range data {
		switch {
		case b >= '0' && b <= '9':
			hasDigit = true
		case b == ',' || b == ' ' || b == '\n' || b == '\r' || b == '\t':
		default:
			return false
		}
	}
	return hasDigit
}

func parseDecimalBytes(data []byte) ([]byte, error) {
	parts := strings.Split(string(data), ",")
	out := make([]byte, 0, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			// Tolerate a trailing comma but reject empty entries in the middle.
			if i == len(parts)-1 {
				continue
			}
			return nil, fmt.Errorf("invalid byte list at position %d", i)
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 255 {
			return nil, fmt.Errorf("invalid byte value %q at position %d", part, i)
		}
		out = append(out, byte(n))
	}
	if len(out) == 0 {
		return nil, errors.New("compressed data is empty")
	}
	return out, nil
}

func inflate(data []byte) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	limited := io.LimitReader(zr, maxJSONOutput+1)
	out, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(out) > maxJSONOutput {
		return nil, errors.New("decompressed chart data is too large")
	}
	return out, nil
}

// normalizeAndMigrate validates the stored-chart map and applies the same
// migrations as Topsters.org's localStorage migration, while preserving every
// unknown field in the chart data.
func normalizeAndMigrate(raw []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var top any
	if err := dec.Decode(&top); err != nil {
		return nil, fmt.Errorf("invalid chart JSON: %w", err)
	}

	switch value := top.(type) {
	case map[string]any:
		if len(value) == 0 {
			return nil, errors.New("the file does not contain any charts")
		}
		out := make(map[string]any, len(value))
		for uuid, entry := range value {
			chartEntry, ok := entry.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("chart %q is not an object", uuid)
			}
			data, ok := chartEntry["data"].(map[string]any)
			if !ok {
				return nil, fmt.Errorf("chart %q is missing chart data", uuid)
			}
			migrateChartData(data)
			out[uuid] = chartEntry
		}
		return json.Marshal(out)
	case []any:
		// Legacy Topsters.org storage used an array of {timestamp, data}.
		if len(value) == 0 {
			return nil, errors.New("the file does not contain any charts")
		}
		out := make(map[string]any, len(value))
		for i, entry := range value {
			chartEntry, ok := entry.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("chart entry %d is not an object", i)
			}
			data, ok := chartEntry["data"].(map[string]any)
			if !ok {
				return nil, fmt.Errorf("chart entry %d is missing chart data", i)
			}
			migrateChartData(data)
			uuid := fmt.Sprintf("legacy-%d", i)
			if id, ok := chartEntry["uuid"].(string); ok && id != "" {
				uuid = id
			}
			out[uuid] = chartEntry
		}
		return json.Marshal(out)
	default:
		return nil, errors.New("chart data must be a JSON object")
	}
}

func migrateChartData(data map[string]any) {
	if bgType, ok := data["backgroundType"].(string); !ok || bgType == "" {
		legacy, _ := data["background"].(map[string]any)
		legacyType := "color"
		legacyValue := ""
		if legacy != nil {
			if t, ok := legacy["type"].(string); ok && t != "" {
				legacyType = t
			}
			if v, ok := legacy["value"].(string); ok {
				legacyValue = v
			}
		}
		data["backgroundType"] = legacyType
		if legacyType == "image" {
			data["backgroundColor"] = "#000000"
			data["backgroundUrl"] = legacyValue
		} else {
			if legacyValue == "" {
				legacyValue = "#000000"
			}
			data["backgroundColor"] = legacyValue
			data["backgroundUrl"] = ""
		}
		// Keep the legacy "background" key intact so no source data is lost.
	}

	if _, ok := data["roundCorners"]; !ok {
		data["roundCorners"] = false
	}
}
