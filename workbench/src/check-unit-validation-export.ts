import { publishedRecord as validationPublishedRecord, VALIDATION_EXPORT_MISSING as VALIDATION_PARSE_MISSING } from "./ui/validation-export-parse.ts";
import { VALIDATION_EXPORT_CSV_FILENAME, VALIDATION_EXPORT_CSV_HEADER, VALIDATION_EXPORT_HONESTY, VALIDATION_EXPORT_MARKDOWN_FILENAME, VALIDATION_EXPORT_MISSING, VALIDATION_EXPORT_SCOPE_NOTE, formatValidationExportCsv, formatValidationExportMarkdown, validationExportCsvFilename, validationExportMarkdownFilename } from "./ui/validation-export.ts";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import type { CheckUnitContext } from "./check-unit-shared.ts";
import { expect, fixtures, splitCsvLine } from "./check-unit-shared.ts";

export function runCheckUnitValidationExport(_ctx: CheckUnitContext): void {
const validationPublished = readFileSync(join(fixtures, "validation-record.txt"), "utf8");
const validationParsed = validationPublishedRecord(validationPublished);
expect(
  validationParsed.role === "validation_inventory" &&
    validationParsed.scheme_count === "2" &&
    validationParsed.quantity_count === "68" &&
    validationParsed.schemes.length === 2,
  "验证清单解析器没有抄下台账头或两份已发表方案",
);
expect(
  validationParsed.schemes[0]?.scheme_id === "scheme-a" &&
    validationParsed.schemes.some((scheme) => scheme.rows.some((row) => row.quantity === "power_margin_w" && row.model_output === "13.728951")),
  "验证清单解析器没有按原文抄下 scheme-a 或功率裕度",
);
const emptyValidationParsed = validationPublishedRecord(null);
const brokenValidationParsed = validationPublishedRecord("not a validation-record");
expect(
  emptyValidationParsed.schemes.length === 0 &&
    emptyValidationParsed.role === VALIDATION_PARSE_MISSING &&
    brokenValidationParsed.schemes.length === 0 &&
    brokenValidationParsed.quantity_count === VALIDATION_PARSE_MISSING,
  "验证清单解析器没有把空输入或非法原文收成 missing",
);
const missingValidationParsed = validationPublishedRecord({
  role: "validation_inventory",
  scheme_count: "缺失",
  schemes: [{ scheme_id: "scheme-gap", rows: [{ quantity: "array_temperature_envelope_low_k", model_output: "缺失" }] }],
});
expect(
  missingValidationParsed.scheme_count === VALIDATION_PARSE_MISSING &&
    missingValidationParsed.schemes[0]?.scheme_id === "scheme-gap" &&
    missingValidationParsed.schemes[0]?.rows[0]?.model_output === VALIDATION_PARSE_MISSING,
  "验证清单解析器没有把「缺失」收成 missing 或保留已发表标识",
);
expect(validationExportMarkdownFilename() === VALIDATION_EXPORT_MARKDOWN_FILENAME && VALIDATION_EXPORT_MARKDOWN_FILENAME === "indigit-sat-validation.md", "验证清单 Markdown 下载文件名不是 indigit-sat-validation.md");
expect(validationExportCsvFilename() === VALIDATION_EXPORT_CSV_FILENAME && VALIDATION_EXPORT_CSV_FILENAME === "indigit-sat-validation.csv", "验证清单 CSV 下载文件名不是 indigit-sat-validation.csv");
const validationMarkdown = formatValidationExportMarkdown(validationPublished);
const validationCsv = formatValidationExportCsv(validationPublished);
expect(validationMarkdown.startsWith("# 验证清单只读摘要\n"), "验证清单 Markdown 标题不对");
expect(validationMarkdown.includes("## 台账") && validationMarkdown.includes("## scheme-a") && validationMarkdown.includes("## scheme-b"), "验证清单 Markdown 没有台账或两份已发表方案");
expect(!validationMarkdown.includes("scheme-6u") && !validationCsv.includes("scheme-6u"), "验证清单摘要补造了未发表的 6U 记录");
expect(validationMarkdown.includes("| `role` | validation_inventory |") && validationMarkdown.includes("| `scientific_status` | unverified |") && validationMarkdown.includes("| `output_marking` | simulated |") && validationMarkdown.includes("| `sat_req_007` | not_satisfied |") && validationMarkdown.includes("| `stage_f_exit` | not_met |") && validationMarkdown.includes("| `accuracy_gate` | pending_owner_and_domain_review |"), "验证清单 Markdown 没有抄下台账头诚实字段");
expect(validationMarkdown.includes("| `calibration_source_role` | separate |") && validationMarkdown.includes("| `validation_source_role` | separate |") && validationMarkdown.includes("| `calibration_source` | missing |") && validationMarkdown.includes("| `validation_source` | missing |") && validationMarkdown.includes("| `literature_role` | input |") && validationMarkdown.includes("| `reference_measurement` | missing |") && validationMarkdown.includes("| `error` | missing |") && validationMarkdown.includes("| `uncertainty` | missing |"), "验证清单 Markdown 没有保持校准/验证来源分开或参考测量缺失");
expect(validationMarkdown.includes("| `scheme_count` | 2 |") && validationMarkdown.includes("| `quantity_count` | 68 |") && validationMarkdown.includes("这是 SAT-REQ-007 的验证台账，不是科学验收"), "验证清单 Markdown 没有抄下已发表方案份数、行数或原文 note");
expect(validationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && validationMarkdown.includes("sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f"), "验证清单 Markdown 没有抄下已发表冻结身份");
expect(validationMarkdown.includes("sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47") && validationMarkdown.includes("sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73"), "验证清单 Markdown 没有抄下已发表源 SHA-256");
expect(validationMarkdown.includes("| value | power_margin_w | W | 13.728951 | simulated | unverified | missing | missing | missing | missing | missing |") && validationMarkdown.includes("| ledger | power_margin_w | W | 13.728951 | simulated | unverified | missing | missing | missing | missing | missing |"), "验证清单 Markdown 没有同时保留对照表和能量账里的方案 A 功率裕度");
expect(validationMarkdown.includes("| value | array_temperature_envelope_low_k | K | missing | simulated | unverified | missing | missing | missing | missing | missing |") && validationMarkdown.includes("| ledger | array_temperature_envelope_low_k | K | missing | simulated | unverified | missing | missing | missing | missing | missing |"), "验证清单 Markdown 没有把方案 B 帆板低值保持 missing");
expect(!validationMarkdown.includes("| value | array_temperature_envelope_low_k | K | 0 |") && !validationMarkdown.includes("| ledger | array_temperature_envelope_low_k | K | 0 |") && !validationMarkdown.includes("| value | array_temperature_envelope_low_k | K | 0.000000 |"), "验证清单 Markdown 把方案 B 帆板低值写成了 0");
expect(validationMarkdown.includes("| value | eclipse_duration_s | s | 2062.580341 | simulated | unverified |") && validationMarkdown.includes("| value | power_margin_w | W | -19.225324 | simulated | unverified |") && validationMarkdown.includes("| eclipse_verdict | eclipse_verdict | label | deficit | simulated | unverified |"), "验证清单 Markdown 没有抄下方案 B 已发表数字");
expect(validationMarkdown.includes("| value | orbit_altitude_m | m | 500000.000000 | assumed | unverified |") && validationMarkdown.includes("| value | nodal_local_time_h | h | 6.000000 | ltan | unverified |") && validationMarkdown.includes("| value | orbit_altitude_m | m | 600000.000000 | assumed | unverified |") && validationMarkdown.includes("| value | nodal_local_time_h | h | 10.500000 | ltan | unverified |"), "验证清单 Markdown 没有抄下已发表高度或 LTAN");
expect((validationMarkdown.match(/^\| (?:value|auxiliary|ledger|eclipse_energy|eclipse_verdict) \|/gm) ?? []).length === 68, "验证清单 Markdown 没有保留全部 68 行已发表量");
expect(validationMarkdown.includes("`simulated`") && validationMarkdown.includes("`unverified`") && validationMarkdown.includes("SAT-REQ-007: not_satisfied") && validationMarkdown.includes("Stage F: not_met"), "验证清单 Markdown 丢掉了诚实边界");
expect(validationMarkdown.includes(VALIDATION_EXPORT_SCOPE_NOTE) && validationMarkdown.includes(VALIDATION_EXPORT_HONESTY) && validationMarkdown.includes("这份台账不是科学验收") && validationMarkdown.includes("浏览器不计算误差、残差或验证") && validationMarkdown.includes("不声称 SAT-REQ-007 或 Stage F 通过"), "验证清单 Markdown 丢掉了范围说明");
expect(!validationMarkdown.includes("measured") && !validationMarkdown.includes("已验证") && !validationMarkdown.includes("SAT-REQ-007: satisfied") && !validationMarkdown.includes("Stage F: met"), "验证清单 Markdown 写成了测量、已验证或阶段通过");
expect(!/\d{4}-\d{2}-\d{2}/.test(validationMarkdown) && !validationMarkdown.includes("/agent") && !validationMarkdown.includes("workbench/public"), "验证清单 Markdown 写入了时间戳或绝对路径");
expect(validationCsv.startsWith(`${VALIDATION_EXPORT_CSV_HEADER.join(",")}\n`), "验证清单 CSV 表头不对");
expect(validationCsv.includes("ledger,validation_inventory,unverified,simulated,not_satisfied,not_met,pending_owner_and_domain_review,separate,separate,missing,missing,none,none,input,not_promoted,missing,missing,missing,false,false,not_a_validation_reference,not_a_validation_error,unchanged,not_rewritten,not_rewritten,2,68,"), "验证清单 CSV 没有抄下台账头");
expect(validationCsv.includes("scheme,validation_inventory,unverified,simulated,not_satisfied,not_met,") && validationCsv.includes(",scheme-a,sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92,sha256:f0c1ccc2eb24931c1cd1ebac500d99b84db209468a03a3f06adfa3f53b27fb47,ltan,") && validationCsv.includes(",scheme-b,sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f,sha256:4e5c0a7a09aa48d6632bb6b0e312519d7f2c2028baf05913d6f791354fe19d73,ltan,"), "验证清单 CSV 没有抄下两份方案冻结身份");
expect(validationCsv.includes(",scheme-a,") && validationCsv.includes(",value,power_margin_w,W,13.728951,simulated,unverified,missing,missing,missing,missing,missing,") && validationCsv.includes(",ledger,power_margin_w,W,13.728951,simulated,unverified,missing,missing,missing,missing,missing,"), "验证清单 CSV 没有同时保留对照表和能量账里的方案 A 功率裕度");
expect(validationCsv.includes(",scheme-b,") && validationCsv.includes(",value,array_temperature_envelope_low_k,K,missing,simulated,unverified,missing,missing,missing,missing,missing,") && validationCsv.includes(",ledger,array_temperature_envelope_low_k,K,missing,simulated,unverified,missing,missing,missing,missing,missing,"), "验证清单 CSV 没有把方案 B 帆板低值保持 missing");
expect(!validationCsv.includes(",array_temperature_envelope_low_k,K,0,") && !validationCsv.includes(",array_temperature_envelope_low_k,K,0.000000,"), "验证清单 CSV 把方案 B 帆板低值写成了 0");
expect(validationCsv.includes(",value,eclipse_duration_s,s,2062.580341,simulated,unverified,") && validationCsv.includes(",value,power_margin_w,W,-19.225324,simulated,unverified,"), "验证清单 CSV 没有抄下方案 B 已发表数字");
expect(validationCsv.trimEnd().split("\n").filter((line) => line.startsWith("inventory,")).length === 68, "验证清单 CSV 没有保留全部 68 行已发表量");
expect(validationCsv.includes("honesty,只读摘要,"), "验证清单 CSV 没有诚实说明行");
expect(validationCsv.includes(VALIDATION_EXPORT_SCOPE_NOTE) && validationCsv.includes("SAT-REQ-007: not_satisfied") && validationCsv.includes("Stage F: not_met"), "验证清单 CSV 没有诚实说明行");
expect(validationCsv.includes(",simulated,unverified,not_satisfied,not_met"), "验证清单 CSV 没有诚实列");
expect(validationCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === VALIDATION_EXPORT_CSV_HEADER.length), "验证清单 CSV 有行列数与表头不一致");
expect(formatValidationExportMarkdown(validationPublished) === validationMarkdown, "同一份验证清单 Markdown 两次格式化结果不一致");
expect(formatValidationExportCsv(validationPublished) === validationCsv, "同一份验证清单 CSV 两次格式化结果不一致");
expect(formatValidationExportMarkdown({ text: validationPublished }) === validationMarkdown, "验证清单 Markdown 没有从已发表原文转写");

const emptyValidationMarkdown = formatValidationExportMarkdown(null);
const emptyValidationCsv = formatValidationExportCsv({});
expect(emptyValidationMarkdown.includes(`## ${VALIDATION_EXPORT_MISSING}`) && emptyValidationMarkdown.includes(`- scheme_id: ${VALIDATION_EXPORT_MISSING}`) && emptyValidationMarkdown.includes(`| \`scheme_count\` | ${VALIDATION_EXPORT_MISSING} |`) && emptyValidationMarkdown.includes(`| \`note\` | ${VALIDATION_EXPORT_MISSING} |`), "空验证清单 Markdown 没有把缺值保持 missing");
expect(emptyValidationMarkdown.includes(VALIDATION_EXPORT_HONESTY) && emptyValidationMarkdown.includes("SAT-REQ-007: not_satisfied") && emptyValidationMarkdown.includes("Stage F: not_met"), "空验证清单 Markdown 丢掉了诚实边界");
expect(!emptyValidationMarkdown.includes("scheme-a") && !emptyValidationMarkdown.includes("13.728951") && !emptyValidationMarkdown.includes("2062.580341") && !emptyValidationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && !emptyValidationMarkdown.includes("scheme-6u"), "空验证清单 Markdown 编造了未发表方案标识、数字或冻结身份");
expect(emptyValidationCsv.startsWith(`${VALIDATION_EXPORT_CSV_HEADER.join(",")}\n`) && emptyValidationCsv.includes("honesty,只读摘要,"), "空验证清单 CSV 没有保留表头或诚实说明");
expect(emptyValidationCsv.includes(`scheme,${VALIDATION_EXPORT_MISSING},`) && emptyValidationCsv.includes(`,${VALIDATION_EXPORT_MISSING},${VALIDATION_EXPORT_MISSING},${VALIDATION_EXPORT_MISSING},`), "空验证清单 CSV 没有把未发表身份保持 missing");
expect(emptyValidationCsv.includes("simulated") && emptyValidationCsv.includes("unverified") && emptyValidationCsv.includes("not_satisfied") && emptyValidationCsv.includes("not_met"), "空验证清单 CSV 丢掉了诚实列");
expect(emptyValidationCsv.trimEnd().split("\n").every((line) => splitCsvLine(line).length === VALIDATION_EXPORT_CSV_HEADER.length), "空验证清单 CSV 行列数与表头不一致");
expect(!emptyValidationCsv.includes("13.728951") && !emptyValidationCsv.includes("scheme-a") && !emptyValidationCsv.includes("scheme-6u"), "空验证清单 CSV 编造了未发表方案或数字");

const failedValidationMarkdown = formatValidationExportMarkdown("not a validation-record");
const failedValidationCsv = formatValidationExportCsv("broken");
expect(!failedValidationMarkdown.includes("scheme-a") && !failedValidationMarkdown.includes("13.728951") && !failedValidationMarkdown.includes("2062.580341") && !failedValidationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92") && !failedValidationMarkdown.includes("quantity_count` | 68"), "失败的验证清单 Markdown 写出了替代摘要");
expect(!failedValidationCsv.includes("scheme-a") && !failedValidationCsv.includes("13.728951") && !failedValidationCsv.includes("2062.580341") && !failedValidationCsv.includes("scheme-6u"), "失败的验证清单 CSV 写出了替代摘要");
expect(failedValidationMarkdown.includes(VALIDATION_EXPORT_HONESTY) && failedValidationMarkdown.includes(`| \`role\` | ${VALIDATION_EXPORT_MISSING} |`) && failedValidationCsv.includes("honesty,只读摘要,"), "失败的验证清单导出没有保持 missing 或诚实边界");

const missingValidation = {
  role: "validation_inventory",
  scheme_count: "缺失",
  quantity_count: "缺失",
  schemes: [{ scheme_id: "scheme-gap", rows: [{ group: "value", quantity: "array_temperature_envelope_low_k", unit: "K", model_output: "缺失" }] }],
};
const missingValidationMarkdown = formatValidationExportMarkdown(missingValidation);
const missingValidationCsv = formatValidationExportCsv(missingValidation);
expect(missingValidationMarkdown.includes("- scheme_id: scheme-gap") && missingValidationMarkdown.includes("- 冻结身份: missing") && missingValidationMarkdown.includes("| value | array_temperature_envelope_low_k | K | missing |") && missingValidationMarkdown.includes("| `scheme_count` | missing |"), "缺值验证清单 Markdown 没有保持 missing");
expect(missingValidationCsv.includes("scheme,validation_inventory,") && missingValidationCsv.includes(",scheme-gap,missing,missing,") && missingValidationCsv.includes(",value,array_temperature_envelope_low_k,K,missing,"), "缺值验证清单 CSV 没有保持 missing");
expect(!missingValidationMarkdown.includes("13.728951") && !missingValidationCsv.includes("2062.580341") && !missingValidationMarkdown.includes("| value | array_temperature_envelope_low_k | K | 0 |") && !missingValidationMarkdown.includes("sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92"), "缺值验证清单导出编造了未发表数字、0 或冻结身份");

const pipeValidationMarkdown = formatValidationExportMarkdown({
  schemes: [{ scheme_id: "scheme|gap", rows: [{ group: "value", quantity: "power_margin_w", model_output: "13|728951", unit: "W" }] }],
});
expect(pipeValidationMarkdown.includes("scheme\\|gap") && pipeValidationMarkdown.includes("13\\|728951"), "验证清单 Markdown 没有转义管道符");
expect(!pipeValidationMarkdown.includes("| value | power_margin_w | W | 13|728951 |"), "验证清单 Markdown 管道符把表格列拆开了");

const escapedValidationCsv = formatValidationExportCsv({
  note: "台账,不是验收",
  schemes: [{ scheme_id: "scheme,gap", frozen_identity: "sha256:gap,\"id\"\n第二行", rows: [{ quantity: "power_margin_w", model_output: "13,728951" }] }],
});
expect(escapedValidationCsv.includes("\"scheme,gap\"") && escapedValidationCsv.includes("\"台账,不是验收\"") && escapedValidationCsv.includes("\"13,728951\""), "验证清单 CSV 没有按 RFC 4180 转义逗号");
expect(escapedValidationCsv.includes("\"sha256:gap,\"\"id\"\"\n第二行\""), "验证清单 CSV 没有按 RFC 4180 转义双引号或换行");
expect(escapedValidationCsv.includes("honesty,只读摘要,"), "验证清单 CSV 转义后没有保留诚实说明行");
expect(splitCsvLine(escapedValidationCsv.split("\n")[0] ?? "").length === VALIDATION_EXPORT_CSV_HEADER.length, "验证清单 CSV 转义表头列数不对");

}
