package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/application"
)

func TestRequireNamedFormat(t *testing.T) {
	for _, spec := range []struct {
		name string
		spec namedOutputFormat
		ok   []struct {
			in   string
			want string
		}
		bad []string
	}{
		{
			name: "compare-report",
			spec: compareReportFormat,
			ok: []struct {
				in   string
				want string
			}{
				{"", application.ReportFormatMarkdown},
				{"md", application.ReportFormatMarkdown},
				{"markdown", application.ReportFormatMarkdown},
				{"json", application.ReportFormatJSON},
				{" MD ", application.ReportFormatMarkdown},
				{" Markdown ", application.ReportFormatMarkdown},
				{" JSON ", application.ReportFormatJSON},
			},
			bad: []string{"xml", "csv", "text", " mdX"},
		},
		{
			name: "doctor",
			spec: doctorFormat,
			ok: []struct {
				in   string
				want string
			}{
				{"", "md"},
				{"md", "md"},
				{"markdown", "md"},
				{"json", "json"},
				{" MD ", "md"},
				{" MARKDOWN ", "md"},
			},
			bad: []string{"text", "xml"},
		},
		{
			name: "scheme-diff",
			spec: schemeDiffFormat,
			ok: []struct {
				in   string
				want string
			}{
				{"", application.ReportFormatMarkdown},
				{"markdown", application.ReportFormatMarkdown},
				{"json", application.ReportFormatJSON},
				{" MARKDOWN ", application.ReportFormatMarkdown},
			},
			bad: []string{"md", "text", "xml"},
		},
		{
			name: "text-or-json",
			spec: textOrJSONFormat,
			ok: []struct {
				in   string
				want string
			}{
				{"", "text"},
				{"text", "text"},
				{"json", "json"},
				{" TEXT ", "text"},
			},
			bad: []string{"md", "markdown", "csv"},
		},
		{
			name: "list-presets",
			spec: listPresetsFormat,
			ok: []struct {
				in   string
				want string
			}{
				{"", "text"},
				{"text", "text"},
				{"markdown", application.ReportFormatMarkdown},
				{"json", application.ReportFormatJSON},
			},
			bad: []string{"md", "csv"},
		},
		{
			name: "list-packs",
			spec: listPacksFormat,
			ok: []struct {
				in   string
				want string
			}{
				{"", "text"},
				{"text", "text"},
				{"markdown", application.ReportFormatMarkdown},
				{"md", application.ReportFormatMarkdown},
				{" MD ", application.ReportFormatMarkdown},
				{"json", application.ReportFormatJSON},
			},
			bad: []string{"csv", "xml"},
		},
	} {
		for _, row := range spec.ok {
			spec := spec
			t.Run(spec.name+"/ok/"+row.in, func(t *testing.T) {
				var stderr bytes.Buffer
				got, ok := requireNamedFormat(row.in, spec.spec, &stderr)
				if !ok {
					t.Fatalf("requireNamedFormat(%q) ok=false stderr=%q", row.in, stderr.String())
				}
				if got != row.want {
					t.Fatalf("got %q want %q", got, row.want)
				}
				if stderr.Len() != 0 {
					t.Fatalf("stderr = %q", stderr.String())
				}
			})
		}
		for _, bad := range spec.bad {
			spec := spec
			t.Run(spec.name+"/bad/"+bad, func(t *testing.T) {
				var stderr bytes.Buffer
				_, ok := requireNamedFormat(bad, spec.spec, &stderr)
				if ok {
					t.Fatal("expected rejection")
				}
				errText := stderr.String()
				if !strings.Contains(errText, "拒绝输入: --format 只能是") {
					t.Fatalf("stderr = %q", errText)
				}
				if !strings.Contains(errText, spec.spec.allowed) {
					t.Fatalf("stderr missing allowed list %q: %q", spec.spec.allowed, errText)
				}
			})
		}
	}
}

func TestRejectReportFormat(t *testing.T) {
	for _, allowCSV := range []bool{false, true} {
		for _, format := range []string{
			application.ReportFormatMarkdown,
			application.ReportFormatJSON,
			application.ReportFormatCSV,
		} {
			format := format
			allowCSV := allowCSV
			if !allowCSV && format == application.ReportFormatCSV {
				continue
			}
			t.Run(strings.Join([]string{
				map[bool]string{true: "csv", false: "no-csv"}[allowCSV],
				format,
			}, "/"), func(t *testing.T) {
				var stderr bytes.Buffer
				if rejectReportFormat(format, allowCSV, &stderr) {
					t.Fatalf("rejectReportFormat(%q, %v) = true", format, allowCSV)
				}
				if stderr.Len() != 0 {
					t.Fatalf("stderr = %q", stderr.String())
				}
			})
		}
	}
	var stderr bytes.Buffer
	if !rejectReportFormat("xml", false, &stderr) {
		t.Fatal("expected rejection")
	}
	if !strings.Contains(stderr.String(), "markdown 或 json") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	stderr.Reset()
	if !rejectReportFormat("xml", true, &stderr) {
		t.Fatal("expected rejection")
	}
	if !strings.Contains(stderr.String(), "markdown、json 或 csv") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestNormalizeFormatInput(t *testing.T) {
	if got := normalizeFormatInput("  JSON  "); got != "json" {
		t.Fatalf("got %q", got)
	}
	if got := normalizeFormatInput(""); got != "" {
		t.Fatalf("empty got %q", got)
	}
}
