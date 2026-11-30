package application

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
	"github.com/leopold1989/indigit-sat/internal/models/ledger"
)

func TestValidationRecordCopiesPublishedQuantities(t *testing.T) {
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	identity, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if identity != "ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92" {
		t.Fatalf("验证清单改变了方案 A 的冻结身份: %s", identity)
	}
	schemeB, hashB := load(t, "../../configs/schemes/scheme-b.json")
	runA, err := Run(base, baseHash)
	if err != nil {
		t.Fatal(err)
	}
	runB, err := Run(schemeB, hashB)
	if err != nil {
		t.Fatal(err)
	}
	text, err := FormatValidationRecord([]ValidationInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: schemeB, SourceSHA256: hashB},
	})
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := core.Identity(base)
	if err != nil {
		t.Fatal(err)
	}
	if again != identity {
		t.Fatalf("发表验证清单改写了方案 A: %s", again)
	}
	for _, want := range []string{
		"role: validation_inventory",
		"scientific_status: unverified",
		"output_marking: simulated",
		"sat_req_007: not_satisfied",
		"stage_f_exit: not_met",
		"accuracy_gate: pending_owner_and_domain_review",
		"calibration_source_role: separate",
		"validation_source_role: separate",
		"calibration_source: missing",
		"validation_source: missing",
		"calibration_set: none",
		"independent_validation_set: none",
		"literature_role: input",
		"registered_literature: not_promoted",
		"reference_measurement: missing",
		"error: missing",
		"uncertainty: missing",
		"simulated_as_measurement: false",
		"simulated_as_validation_reference: false",
		"optional_eclipse_reference: not_a_validation_reference",
		"time_refinement: not_a_validation_error",
		"authorized_factors: unchanged",
		"energy_ledger: not_rewritten",
		"orbit_inputs: not_rewritten",
		"scheme_count: 2",
		"scheme_id: scheme-a",
		"frozen_identity: sha256:" + identity,
		"scheme_id: scheme-b",
		"node_kind: ltan",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("验证清单缺少 %q\n%s", want, text)
		}
	}
	for _, banned := range []string{
		"measured",
		"calibrated",
		"official_spec",
		"thermal_vacuum",
		"flight_data",
		"2053.227009",
		"refinement\t",
		"sat_req_007: satisfied",
		"stage_f_exit: met",
	} {
		if strings.Contains(text, banned) {
			t.Fatalf("验证清单写入了不该出现的 %q", banned)
		}
	}
	blocks := strings.Split(text, "indigit-sat validation-scheme\n")
	if len(blocks) != 3 {
		t.Fatalf("方案块数量 = %d", len(blocks)-1)
	}
	assertInventoryCopiesRun(t, blocks[1], runA)
	assertInventoryCopiesRun(t, blocks[2], runB)
	if !strings.Contains(blocks[2], "inventory\tvalue\tarray_temperature_envelope_low_k\tK\tmissing\tsimulated\tunverified\tmissing\tmissing\tmissing\tmissing\tmissing\n") {
		t.Fatal("方案 B 的帆板低值被填上了，或误差不再是 missing")
	}
	published, err := os.ReadFile("../../workbench/public/fixtures/validation-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(published) != text {
		t.Fatal("validation-record.txt 与命令行原文不一致")
	}
}

func TestValidationRecordRejectsEmptyOrDuplicate(t *testing.T) {
	if _, err := FormatValidationRecord(nil); err == nil {
		t.Fatal("空清单应拒绝")
	}
	base, baseHash := load(t, "../../configs/schemes/scheme-a.json")
	copyScheme := base
	copyScheme.ID = base.ID
	if _, err := FormatValidationRecord([]ValidationInput{
		{Scheme: base, SourceSHA256: baseHash},
		{Scheme: copyScheme, SourceSHA256: baseHash},
	}); err == nil {
		t.Fatal("重复方案应拒绝")
	}
}

func assertInventoryCopiesRun(t *testing.T, block string, result Result) {
	t.Helper()
	lines := inventoryLines(t, block)
	want := inventoryRows(result)
	if len(lines) != len(want) {
		t.Fatalf("%s 的清单行数 = %d，已发表行数 = %d", result.SchemeID, len(lines), len(want))
	}
	for i, row := range want {
		fields := strings.Split(lines[i], "\t")
		if len(fields) != 12 {
			t.Fatalf("%s 第 %d 行不是 12 列: %s", result.SchemeID, i, lines[i])
		}
		if fields[0] != "inventory" || fields[1] != row.group || fields[2] != row.name || fields[3] != row.unit || fields[4] != row.modelOutput || fields[5] != row.marking {
			t.Fatalf("%s 第 %d 行没有抄已发表量:\n%s\nwant %s %s %s %s %s", result.SchemeID, i, lines[i], row.group, row.name, row.unit, row.modelOutput, row.marking)
		}
		if fields[6] != core.ScientificStatusUnverified {
			t.Fatalf("%s 的科学状态被改成 %s", row.name, fields[6])
		}
		for _, gap := range fields[7:] {
			if gap != "missing" {
				t.Fatalf("%s 的参考、误差、不确定度或来源不是 missing: %s", row.name, lines[i])
			}
		}
		if row.marking == core.OutputMarkingSimulated && fields[5] != core.OutputMarkingSimulated {
			t.Fatalf("%s 的模型输出标记被改了", row.name)
		}
	}
	if !strings.Contains(block, "inventory\tledger\t"+ledger.NameBodyTemperatureLow+"\t") {
		t.Fatal("能量账的本体温度没有抄进清单")
	}
}

func inventoryLines(t *testing.T, block string) []string {
	t.Helper()
	var lines []string
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(line, "inventory\t") {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		t.Fatal("方案块没有清单行")
	}
	return lines
}
