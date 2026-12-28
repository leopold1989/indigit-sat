import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, fixtures } from "./check-fixtures-shared.ts";
import { parseScreening, visibleRows, type View } from "./screening.ts";
import { alignScreening, type PairView } from "./screening-compare.ts";
import { pairCsv, pairMarkdown, screeningCsv, screeningMarkdown } from "./screening-export.ts";

export function checkScreeningFixtures(): void {
  checkPairs();
  for (const [file, id, totals] of [
    ["scheme-a", "scheme-a", [7, 2, 5, 0]],
    ["scheme-6u-dd", "scheme-6u-dd", [7, 2, 3, 2]],
    ["scheme-3u-dd", "scheme-3u-dd", [7, 2, 3, 2]],
    ["grid-3u", "scheme-3u-dd", [12, 3, 6, 3]],
  ] as const) {
    const data = parseScreening(readFileSync(join(fixtures, "screening", file + ".json"), "utf8"));
    expect(data.report.baseline_id === id, file + " 基线错误");
    const views: View[] = ["all", "pass", "fail", "unknown"];
    views.forEach((view, i) => {
      const shown = visibleRows(data, view);
      const csv = screeningCsv(data, view).trimEnd().split("\n");
      const md = screeningMarkdown(data, view);
      expect(shown.length === totals[i] && csv.length === shown.length + 1, file + " 筛选计数错误");
      expect(md.includes(data.report.baseline_source_sha256) && md.includes("not_satisfied"), file + " 缺少来源或状态");
      shown.forEach(({ point, status }, j) => {
        const line = csv[j + 1] ?? "";
        const coords = "param_value" in point ? [point.param_value] : [point.x_value, point.y_value];
        const fields = [point.index, ...coords, point.power_margin_w, point.temp_min_c, point.temp_max_c, status];
        expect(line.startsWith(fields.join(",") + ",") && md.includes("| " + fields.join(" | ") + " |"), file + " 导出序号、坐标或判定错误");
        expect(line.includes(point.frozen_identity) && line.includes(data.report.baseline_frozen_identity), file + " 缺少冻结身份");
      });
    });
  }
}

function checkPairs(): void {
  checkDivergentReasons();
  const read = (file: string) => parseScreening(readFileSync(join(fixtures, "screening", "pair", file + ".json"), "utf8"));
  for (const [left, right, totals, indices] of [
    ["sweep-3u-ltan", "sweep-6u-ltan", [7, 1, 2, 5], [2]],
    ["sweep-grid-3u", "sweep-grid-6u", [12, 3, 3, 9], [3, 4, 5]],
  ] as const) {
    const pair = alignScreening(read(left), read(right));
    const { groups } = pair;
    expect(groups.different.map((p) => p.a.point.index).join() === indices.join(), left + " 差异点错误");
    expect(groups.missing.some((p) => p.a.status === "fail" && p.b.status === "fail"), left + " 未通过点的缺失项被遗漏");
    const views: PairView[] = ["all", "different", "both", "missing"];
    views.forEach((view, i) => {
      const csv = pairCsv(pair, view).trimEnd().split("\n");
      const md = pairMarkdown(pair, view);
      expect(csv.length === groups[view].length + 1 && groups[view].length === totals[i], left + " 对照计数错误");
      groups[view].forEach(({ a, b }, j) => {
        const line = csv[j + 1] ?? "";
        const p = a.point;
        const coords = "param_value" in p ? [p.param_value] : [p.x_value, p.y_value];
        const fields = [p.index, ...coords, p.power_margin_w];
        expect(line.startsWith(fields.join(",") + ",") && md.includes("| " + fields.join(" | ") + " |"), left + " 坐标不一致");
        for (const [report, row] of [[pair.a.report, a], [pair.b.report, b]] as const) {
          for (const value of [report.baseline_id, report.baseline_source_sha256, report.baseline_frozen_identity,
            row.point.frozen_identity, row.point.power_margin_w, row.status, "≥ 3 W", "≤ 70 °C",
            "simulated", "unverified", "not_satisfied", "not_met"]) {
            expect(line.includes(value) && md.includes(value), left + " 对照导出遗漏 " + value);
          }
        }
      });
    });
  }
}

function checkDivergentReasons(): void {
  const [a, b] = ["3u", "6u"].map((size) =>
    parseScreening(readFileSync(join(fixtures, "screening", "pair", "checks-" + size + ".json"), "utf8")));
  const pair = alignScreening(a!, b!);
  expect(pair.groups.different.length === 1 && pair.groups.detail.length === 1, "总判定与逐项差异混淆");
  expect(pair.groups.power_margin_w.length === 1 && !pair.groups.temp_min_c.length && pair.groups.temp_max_c.length === 2, "逐项差异计数");
  const point = pair.groups.detail[0]!;
  expect(point.a.point.index === 3 && point.a.status === "fail" && point.b.status === "fail" &&
    point.changes.join() === "temp_max_c", "总判定相同的原因未正确定位");
  const reversed = alignScreening(b!, a!);
  expect(reversed.groups.detail[0]!.b.point.frozen_identity === point.a.point.frozen_identity, "交换后冻结身份错误");
  for (const view of ["detail", "temp_max_c", "power_margin_w", "temp_min_c"] as const) {
    const lines = pairCsv(pair, view).trimEnd().split("\n");
    const md = pairMarkdown(pair, view);
    expect(lines[0]!.includes("changed_checks") && md.includes("changed_checks"), "导出未说明差异项");
    expect(lines.length === pair.groups[view].length + 1, "导出未按单项差异过滤");
    pair.groups[view].forEach((row, i) => {
      const field = row.changes.join(" / ");
      expect(lines[i + 1]!.includes("," + field + ",") && md.includes("| " + field + " |"), "逐项差异列与视图不一致");
    });
  }
}
