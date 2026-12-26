import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { parseScreening, reason, ruleText, visibleRows } from "./screening.ts";
import { screeningCsv, screeningMarkdown } from "./screening-export.ts";

export function checkScreening(): void {
  const raw = readFileSync(new URL("../public/fixtures/screening/scheme-3u-dd.json", import.meta.url), "utf8");
  const data = parseScreening(raw);
  assert.deepEqual(visibleRows(data, "unknown").map((row) => row.point.index), [2, 3]);
  assert.match(ruleText(data), /功率裕度 ≥ 0 W/);
  assert.match(reason(data.rows[2]!), /最低温度缺失/);
  assert.match(reason(data.rows[4]!), /功率裕度低于下限.*最低温度缺失/);
  assert.match(screeningCsv(data, "unknown"), /missing/);
  assert.match(screeningMarkdown(data, "fail"), /selection: `fail`/);
  for (const [before, after] of [
    ['"unknown": 2', '"unknown": 1'], ['"operator": ">="', '"operator": "<="'],
    ['"unit": "W"', '"unit": "kW"'], ['"status": "pass"', '"status": "unknown"'],
    ['"index": 1', '"index": 5'], ['"unverified"', '"verified"'],
    ['"temp_min_c": "missing"', '"temp_min_c": "0.000000"'],
  ] as const) {
    assert.throws(() => parseScreening(raw.replace(before, after)));
  }
  const old = readFileSync(new URL("../public/fixtures/sweep-ltan.json", import.meta.url), "utf8");
  assert.throws(() => parseScreening(old), /没有筛选条件/);
  const local = parseScreening(raw.replace('"baseline_id": "scheme-3u-dd"', '"baseline_id": "=1+2"'));
  assert.ok(screeningCsv(local, "pass").includes("'=1+2"));
}
