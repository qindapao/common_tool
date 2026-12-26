package qqjson

import (
	"encoding/json"
	"strings"
	"testing"

	"common_tool/pkg/sh"

	"github.com/tidwall/gjson"
)

func TestParseTypedValuePreservesJSONNumber(t *testing.T) {
	for _, number := range []string{"1", "1.0", "1e3", "9007199254740993"} {
		value, err := parseTypedValue("j:" + number)
		if err != nil {
			t.Fatalf("parseTypedValue(%q): %v", number, err)
		}
		raw, ok := value.(json.RawMessage)
		if !ok || string(raw) != number {
			t.Errorf("parseTypedValue(%q) = %#v, want json.RawMessage(%q)", number, value, number)
		}
	}
}

func TestParseTypedValuePreservesJSONValues(t *testing.T) {
	for _, content := range []string{
		`"hello"`,
		`""`,
		`true`,
		`false`,
		`null`,
		`[]`,
		`{}`,
		`[1,null,{"k":1}]`,
		`{"k":1}`,
	} {
		value, err := parseTypedValue("j:" + content)
		if err != nil {
			t.Fatalf("parseTypedValue(%q): %v", content, err)
		}
		raw, ok := value.(json.RawMessage)
		if !ok || string(raw) != content {
			t.Errorf("parseTypedValue(%q) = %#v, want json.RawMessage(%q)", content, value, content)
		}
	}
}

func TestPrefixValuePreservesNumberText(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"1.0", "i:1.0"},
		{"1e3", "i:1e3"},
		{"9007199254740993", "i:9007199254740993"},
	} {
		if got := prefixValue(gjson.Parse(tc.raw)); got != tc.want {
			t.Errorf("prefixValue(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestFormatJSONHumanPreservesNumberText(t *testing.T) {
	got := string(formatJSON(
		[]byte(`{"big":9007199254740993,"f":1.0,"e":1e3}`),
		JSONFormatHuman,
		"\x1c",
	))
	for _, want := range []string{
		"i:9007199254740993",
		"i:1.0",
		"i:1e3",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("human output missing %q:\n%s", want, got)
		}
	}
}

func TestFormatJSONTriePreservesNumberText(t *testing.T) {
	sep := "\x1c"
	for _, number := range []string{
		"1",
		"1.0",
		"1e3",
		"3.1415926535897932384626",
		"9007199254740993",
		"-0",
	} {
		data := []byte(`{"n":` + number + `}`)
		got := string(formatJSON(data, JSONFormatTrie, sep))
		want := " [" + sh.BashANSIQuote("{n}"+sep) + "]=" + sh.BashANSIQuote(number+sep)
		if got != want {
			t.Errorf("number %q: got %q, want %q", number, got, want)
		}
	}
}
