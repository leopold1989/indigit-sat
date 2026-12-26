import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, fixtures } from "./check-fixtures-shared.ts";
import { parseScreening, visibleRows, type View } from "./screening.ts";
import { screeningCsv, screeningMarkdown } from "./screening-export.ts";

export function checkScreeningFixtures(): void {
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
