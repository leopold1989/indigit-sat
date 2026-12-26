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
