package application

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestDecodeTradePackJSONBoundaries(t *testing.T) {
	t.Parallel()
	type payload struct {
		Title string `json:"title"`
	}
	cases := []struct {
		name            string
		raw             string
		disallowUnknown bool
		wantErr         bool
		wantExtra       bool
	}{
		{name: "valid object", raw: `{"title":"pack"}`, disallowUnknown: true},
		{name: "unknown field rejected", raw: `{"title":"pack","extra":1}`, disallowUnknown: true, wantErr: true},
		{name: "unknown allowed", raw: `{"title":"pack","extra":1}`, disallowUnknown: false},
		{name: "trailing object", raw: `{"title":"pack"}{}`, disallowUnknown: true, wantExtra: true},
		{name: "trailing whitespace only", raw: `{"title":"pack"}   `, disallowUnknown: true},
		{name: "invalid json", raw: `{`, disallowUnknown: true, wantErr: true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var dest payload
			parseErr, extra := decodeTradePackJSON([]byte(tc.raw), &dest, tc.disallowUnknown)
			if tc.wantErr {
				if parseErr == nil {
					t.Fatal("expected parse error")
				}
				return
			}
			if parseErr != nil {
				t.Fatalf("parse error = %v", parseErr)
			}
			if extra != tc.wantExtra {
				t.Fatalf("extra = %v, want %v", extra, tc.wantExtra)
			}
			if dest.Title != "pack" && strings.Contains(tc.raw, `"title":"pack"`) {
				t.Fatalf("title = %q", dest.Title)
			}
		})
	}
}

func TestTradePackContentDigestAndMarkdownCode(t *testing.T) {
	t.Parallel()
	body := []byte("artifact bytes")
	n, digest := tradePackContentDigest(body)
	if n != len(body) {
		t.Fatalf("len = %d, want %d", n, len(body))
	}
	wantHash := prefixedSHA256(core.HashBytes(body))
	if digest != wantHash {
		t.Fatalf("digest = %q, want %q", digest, wantHash)
	}
	if got := tradePackMarkdownCode("path.json"); got != "`path.json`" {
		t.Fatalf("markdown code = %q", got)
	}
}

func TestTradePackMarkdownTableHelpers(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	writeMarkdownTableHead(&b, "a", "b")
	writeMarkdownTableRow(&b, "1", "2")
	want := "| a | b |\n|---|---|\n| 1 | 2 |\n"
	if b.String() != want {
		t.Fatalf("table =\n%q\nwant\n%q", b.String(), want)
	}
	var empty strings.Builder
	writeMarkdownTableHead(&empty)
	if empty.String() != "|  |\n|\n" {
		t.Fatalf("empty head = %q", empty.String())
	}
}

func TestSortedStringKeysAndUnion(t *testing.T) {
	t.Parallel()
	left := map[string]int{"b": 1, "a": 2}
	right := map[string]int{"c": 3, "a": 4}
	if got := sortedStringKeys(left); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("sorted left = %#v", got)
	}
	union := sortedUnionKeys(left, right)
	if len(union) != 3 || union[0] != "a" || union[1] != "b" || union[2] != "c" {
		t.Fatalf("union = %#v", union)
	}
	if got := sortedUnionKeys(map[string]int{}, map[string]int{}); len(got) != 0 {
		t.Fatalf("empty union = %#v", got)
	}
}

func TestIndexTradePackBy(t *testing.T) {
	t.Parallel()
	type item struct {
		ID string
	}
	items := []item{{ID: "b"}, {ID: "a"}, {ID: "b"}}
	m := indexTradePackBy(items, func(i item) string { return i.ID })
	if len(m) != 2 || m["a"].ID != "a" || m["b"].ID != "b" {
		t.Fatalf("index = %#v", m)
	}
	if got := indexTradePackBy([]item{}, func(i item) string { return i.ID }); len(got) != 0 {
		t.Fatalf("empty index = %#v", got)
	}
}

func TestInspectTradePackArtifactDeclBoundaries(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	cases := []struct {
		name      string
		file      string
		nbytes    int
		sha       string
		canon     bool
		wantPath  bool
		wantDup   bool
		wantNeg   bool
		wantEmpty bool
		wantKey   string
	}{
		{name: "legal", file: "artifacts/compare.json", nbytes: 10, sha: "abc", canon: true, wantKey: "artifacts/compare.json"},
		{name: "raw name non canon", file: "a/./b.json", nbytes: 1, sha: "x", canon: false, wantKey: "a/./b.json"},
		{name: "bad path", file: "../x", nbytes: 1, sha: "x", wantPath: true},
		{name: "negative bytes", file: "x.json", nbytes: -1, sha: "abc", wantNeg: true, wantKey: "x.json"},
		{name: "empty sha", file: "x.json", nbytes: 0, sha: "  ", wantEmpty: true, wantKey: "x.json"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			localSeen := make(map[string]bool)
			for k, v := range seen {
				localSeen[k] = v
			}
			decl := inspectTradePackArtifactDecl(tc.file, tc.nbytes, tc.sha, localSeen, tc.canon)
			if tc.wantPath {
				if decl.pathErr == nil {
					t.Fatal("expected path error")
				}
				return
			}
			if decl.pathErr != nil {
				t.Fatalf("path error = %v", decl.pathErr)
			}
			if tc.wantKey != "" && decl.key != tc.wantKey && !(tc.canon && decl.key == canonicalTradePackRel(tc.file)) {
				t.Fatalf("key = %q, want %q", decl.key, tc.wantKey)
			}
			if tc.wantNeg != decl.negBytes {
				t.Fatalf("negBytes = %v, want %v", decl.negBytes, tc.wantNeg)
			}
			if tc.wantEmpty != decl.emptySHA {
				t.Fatalf("emptySHA = %v, want %v", decl.emptySHA, tc.wantEmpty)
			}
		})
	}

	seen = make(map[string]bool)
	first := inspectTradePackArtifactDecl("dup.json", 1, "sha", seen, true)
	if first.dup || first.pathErr != nil {
		t.Fatalf("first decl = %+v", first)
	}
	second := inspectTradePackArtifactDecl("dup.json", 2, "sha2", seen, true)
	if !second.dup {
		t.Fatalf("second decl = %+v", second)
	}
}

func TestTradePackJSONHonestyField(t *testing.T) {
	t.Parallel()
	honesty := ReportHonesty{
		OutputMarking:    core.OutputMarkingSimulated,
		ScientificStatus: core.ScientificStatusUnverified,
		SatReq007:        SatReq007NotSatisfied,
		StageF:           StageFNotMet,
	}
	pick := func(h ReportHonesty) string { return h.OutputMarking }
	if got := tradePackJSONHonestyField("", &honesty, pick); got != core.OutputMarkingSimulated {
		t.Fatalf("fallback = %q", got)
	}
	if got := tradePackJSONHonestyField("top", &honesty, pick); got != "top" {
		t.Fatalf("top wins = %q", got)
	}
	if got := tradePackJSONHonestyField("  ", &honesty, pick); got != core.OutputMarkingSimulated {
		t.Fatalf("trimmed empty uses honesty = %q", got)
	}
	if got := tradePackJSONHonestyField("", nil, pick); got != "" {
		t.Fatalf("nil honesty = %q", got)
	}
}

func TestFirstTradePackErrorAndCountVerifyResults(t *testing.T) {
	t.Parallel()
	errA := errors.New("a")
	errB := errors.New("b")
	if got := firstTradePackError(nil, nil, errA, errB); got != errA {
		t.Fatalf("first error = %v", got)
	}
	if got := firstTradePackError(nil, nil); got != nil {
		t.Fatalf("no error = %v", got)
	}

	checks := []TradePackVerifyCheck{
		{OK: true},
		{OK: false},
		{OK: true},
		{OK: false},
		{OK: false},
	}
	passed, failed := countTradePackVerifyResults(checks)
	if passed != 2 || failed != 3 {
		t.Fatalf("passed=%d failed=%d", passed, failed)
	}
	passed, failed = countTradePackVerifyResults(nil)
	if passed != 0 || failed != 0 {
		t.Fatalf("empty counts passed=%d failed=%d", passed, failed)
	}
}

func TestDecodeTradePackJSONHonestyPayloadShape(t *testing.T) {
	t.Parallel()
	raw := []byte(`{"output_marking":"simulated","scientific_status":"unverified","honesty":{"sat_req_007":"not_satisfied","stage_f":"not_met"}}`)
	var payload struct {
		OutputMarking    string          `json:"output_marking"`
		ScientificStatus string          `json:"scientific_status"`
		Honesty          *ReportHonesty  `json:"honesty"`
		Extra            json.RawMessage `json:"extra"`
	}
	parseErr, extra := decodeTradePackJSON(raw, &payload, false)
	if parseErr != nil || extra {
		t.Fatalf("parseErr=%v extra=%v", parseErr, extra)
	}
	if payload.OutputMarking != core.OutputMarkingSimulated || payload.ScientificStatus != core.ScientificStatusUnverified {
		t.Fatalf("payload = %#v", payload)
	}
	if payload.Honesty == nil || payload.Honesty.SatReq007 != SatReq007NotSatisfied || payload.Honesty.StageF != StageFNotMet {
		t.Fatalf("honesty = %#v", payload.Honesty)
	}
}
