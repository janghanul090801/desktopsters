package topster

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeWebsiteFixture(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "sample.topster"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Decode(string(data))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	var charts map[string]struct {
		Timestamp        int64          `json:"timestamp"`
		ExtraStoredField string         `json:"extraStoredField"`
		Data             map[string]any `json:"data"`
	}
	if err := json.Unmarshal(out, &charts); err != nil {
		t.Fatalf("decoded JSON invalid: %v", err)
	}
	if len(charts) != 2 {
		t.Fatalf("expected 2 charts, got %d", len(charts))
	}

	main := charts["11111111-2222-3333-4444-555555555555"]
	if main.Timestamp != 1735689600000 {
		t.Errorf("timestamp not preserved: %d", main.Timestamp)
	}
	if main.ExtraStoredField != "also-keep" {
		t.Errorf("unknown stored-chart field was dropped: %q", main.ExtraStoredField)
	}
	if main.Data["title"] != "My Chart" {
		t.Errorf("title mismatch: %v", main.Data["title"])
	}
	if main.Data["backgroundType"] != "color" || main.Data["backgroundColor"] != "#123456" {
		t.Errorf("background fields changed: %v / %v", main.Data["backgroundType"], main.Data["backgroundColor"])
	}
	if _, ok := main.Data["futureOption"]; !ok {
		t.Error("unknown chart field futureOption was dropped")
	}
	items, ok := main.Data["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("items mismatch: %#v", main.Data["items"])
	}
	first, _ := items[0].(map[string]any)
	if first["customField"] != "keep-me" {
		t.Error("unknown item field was dropped")
	}

	legacy := charts["legacy-chart"]
	if legacy.Data["backgroundType"] != "image" {
		t.Errorf("legacy backgroundType migration failed: %v", legacy.Data["backgroundType"])
	}
	if legacy.Data["backgroundUrl"] != "https://example.com/bg.png" {
		t.Errorf("legacy backgroundUrl migration failed: %v", legacy.Data["backgroundUrl"])
	}
	if legacy.Data["backgroundColor"] != "#000000" {
		t.Errorf("legacy backgroundColor migration failed: %v", legacy.Data["backgroundColor"])
	}
	if legacy.Data["roundCorners"] != false {
		t.Errorf("roundCorners default migration failed: %v", legacy.Data["roundCorners"])
	}
	if _, ok := legacy.Data["background"]; !ok {
		t.Error("legacy background object should be preserved")
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	input := []byte(`{
		"abc": {
			"timestamp": 123,
			"data": {
				"title": "Round Trip — 제목",
				"items": [{"title":"A","coverURL":"https://example.com/a.png"}, null],
				"size": {"x":5,"y":5},
				"backgroundUrl":"", "backgroundColor":"#000000", "backgroundType":"color",
				"showNumbers":false, "showTitles":true, "gap":20, "roundCorners":false,
				"unknown": true
			}
		}
	}`)

	encoded, err := Encode(input)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	// The website stores ASCII decimal bytes inside Base64.
	csvBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("encoded data is not base64: %v", err)
	}
	if !looksLikeDecimalList(csvBytes) {
		t.Fatalf("encoded payload is not a decimal byte list: %q", string(csvBytes[:min(30, len(csvBytes))]))
	}

	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	var got map[string]map[string]any
	if err := json.Unmarshal(decoded, &got); err != nil {
		t.Fatal(err)
	}
	data := got["abc"]["data"].(map[string]any)
	if data["title"] != "Round Trip — 제목" {
		t.Errorf("UTF-8 title mismatch: %v", data["title"])
	}
	if data["unknown"] != true {
		t.Error("unknown field was not preserved through round trip")
	}
}

func TestDecodeRawZlibBase64AndPlainJSON(t *testing.T) {
	input := `{"id":{"timestamp":1,"data":{"title":"Raw","items":[],"size":{"x":1,"y":1},"backgroundType":"color","backgroundColor":"#000000","backgroundUrl":"","showNumbers":false,"showTitles":false,"gap":0,"roundCorners":false}}}`

	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	_, _ = zw.Write([]byte(input))
	_ = zw.Close()
	raw := base64.StdEncoding.EncodeToString(compressed.Bytes())
	if out, err := Decode(raw); err != nil || !strings.Contains(string(out), `"Raw"`) {
		t.Fatalf("raw zlib base64 decode failed: %v %s", err, out)
	}

	if out, err := Decode(input); err != nil || !strings.Contains(string(out), `"Raw"`) {
		t.Fatalf("plain JSON decode failed: %v %s", err, out)
	}
}

func TestDecodeErrors(t *testing.T) {
	cases := map[string]string{
		"empty":         "",
		"bad base64":    "!!!not-base64!!!",
		"empty json":    "{}",
		"missing data":  `{"id":{"timestamp":1}}`,
		"invalid bytes": base64.StdEncoding.EncodeToString([]byte("999,1,2")),
	}
	for name, input := range cases {
		if _, err := Decode(input); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}

func TestEncodeErrors(t *testing.T) {
	for _, input := range []string{"", "not json", "{}", "[]", `{"a":`} {
		if _, err := Encode([]byte(input)); err == nil {
			t.Errorf("Encode(%q): expected error", input)
		}
	}
}
