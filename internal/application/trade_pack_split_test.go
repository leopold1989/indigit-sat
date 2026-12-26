package application

import (
	"errors"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func TestValidateTradePackSafeIDBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		id      string
		preseed string
		wantErr bool
		wantDup bool
	}{
		{name: "valid", id: "alt-1"},
		{name: "empty", id: "", wantErr: true},
		{name: "uppercase", id: "Alt", wantErr: true},
		{name: "leading underscore", id: "_bad", wantErr: true},
		{name: "duplicate", id: "dup", preseed: "dup", wantErr: true, wantDup: true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			local := make(map[string]bool)
			if tc.preseed != "" {
				local[tc.preseed] = true
			}
			err := validateTradePackSafeID("sweeps[0].id", tc.id, local)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				var ie *core.InputError
				if !errors.As(err, &ie) {
					t.Fatalf("error type = %T", err)
				}
				if tc.wantDup && !strings.Contains(ie.Reason, "重复") {
					t.Fatalf("reason = %q", ie.Reason)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateTradePackSafeID: %v", err)
			}
			if !local[tc.id] {
				t.Fatalf("seen missing %q", tc.id)
			}
		})
	}
}

func TestValidateTradePackSchemePathBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "preset scheme-a", value: "preset:scheme-a"},
		{name: "relative path", value: "../configs/schemes/scheme-a.json"},
		{name: "empty", value: "  ", wantErr: true},
		{name: "illegal preset", value: "preset:Scheme-A", wantErr: true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateTradePackSchemePath("compare.a", tc.value)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("validateTradePackSchemePath: %v", err)
			}
		})
	}
}

func TestValidateTradePackSweepParamBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		param   string
		wantErr bool
	}{
		{name: "altitude", param: SweepParamAltitudeM},
		{name: "empty", param: "", wantErr: true},
		{name: "unknown", param: "mass_kg", wantErr: true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateTradePackSweepParam("sweeps[0].param", tc.param)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				var ie *core.InputError
				if !errors.As(err, &ie) {
					t.Fatalf("error = %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateTradePackSweepParam: %v", err)
			}
		})
	}
}

func TestValidateTradePackFileNameBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{name: "basename", file: "compare.json"},
		{name: "empty", file: "", wantErr: true},
		{name: "traversal", file: "../compare.json", wantErr: true},
		{name: "nested", file: "artifacts/compare.json", wantErr: true},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := validateTradePackFileName(tc.file)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("validateTradePackFileName: %v", err)
			}
		})
	}
}

func TestValidateTradePackArtifactNamesBoundaries(t *testing.T) {
	t.Parallel()
	if err := validateTradePackArtifactNames(TradePackSpec{
		Compare: &TradePackCompare{A: "preset:scheme-a", B: "preset:scheme-b"},
	}); err != nil {
		t.Fatalf("compare-only spec: %v", err)
	}

	dupSweep := TradePackSpec{
		Sweeps: []TradePackSweep{
			{ID: "alt"},
			{ID: "alt"},
		},
	}
	err := validateTradePackArtifactNames(dupSweep)
	if err == nil {
		t.Fatal("duplicate sweep artifact names should fail")
	}
	var ie *core.InputError
	if !errors.As(err, &ie) || !strings.Contains(ie.Reason, "不得重复") {
		t.Fatalf("error = %v", err)
	}
}

func TestJoinTradePackHonestyPartsBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   []string
		want string
	}{
		{name: "empty", in: nil, want: "对照、权衡表和扫频"},
		{name: "one", in: []string{"方案摘要"}, want: "方案摘要"},
		{name: "two", in: []string{"对照", "扫频"}, want: "对照和扫频"},
		{name: "three", in: []string{"对照", "扫频", "二维网格"}, want: "对照、扫频和二维网格"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := joinTradePackHonestyParts(tc.in); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestArtifactsFromFilesBoundaries(t *testing.T) {
	t.Parallel()
	if got := artifactsFromFiles(nil); len(got) != 0 {
		t.Fatalf("nil input = %#v", got)
	}
	files := []TradePackFile{
		{Name: "a.json", Bytes: []byte("alpha")},
		{Name: "b.json", Bytes: []byte("beta")},
	}
	arts := artifactsFromFiles(files)
	if len(arts) != 2 || arts[0].Name != "a.json" || arts[0].Bytes != 5 || arts[0].SHA256 == "" {
		t.Fatalf("artifacts = %#v", arts)
	}
}

func TestFormatTradePackReadmeBoundaries(t *testing.T) {
	t.Parallel()
	honesty := defaultReportHonesty("note")
	schemes := []TradePackScheme{{SchemeID: "scheme-a", FrozenIdentity: "sha256:aa", SourceSHA256: "sha256:bb"}}
	artifacts := []TradePackArtifact{{Name: "compare.json", Bytes: 12, SHA256: "sha256:cc"}}
	readme := formatTradePackReadme("SSO 资料包", schemes, artifacts, honesty)
	for _, fragment := range []string{
		"# SSO 资料包",
		tradePackHeadline,
		tradePackManifestName,
		"scheme-a",
		"compare.json",
		core.OutputMarkingSimulated,
		core.ScientificStatusUnverified,
	} {
		if !strings.Contains(readme, fragment) {
			t.Fatalf("readme missing %q:\n%s", fragment, readme)
		}
	}
}
