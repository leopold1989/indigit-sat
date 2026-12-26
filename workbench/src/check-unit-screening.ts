import { alignScreening } from "./screening-compare.ts";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { parseScreening, reason, ruleText, visibleRows } from "./screening.ts";
import { pairCsv, pairMarkdown, screeningCsv, screeningMarkdown } from "./screening-export.ts";

export function checkScreening(): void {
  checkPair();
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

function checkPair(): void {
  const read = (file: string) => readFileSync(new URL("../public/fixtures/screening/pair/" + file + ".json", import.meta.url), "utf8");
  const a = parseScreening(read("sweep-3u-ltan"));
  const text = read("sweep-6u-ltan");
  const b = parseScreening(text);
  for (const [before, after, error] of [
    ["sso-trade-estimate/v0", "other", /模型标识/],
    ['"node_kind": "ltan"', '"node_kind": "ltdn"', /节点类型/],
    ['"threshold": 3', '"threshold": 0', /筛选条件/],
    ['"param": "ltan_hours"', '"param": "altitude_m"', /采样轴/],
    ['"step": "1.000000"', '"step": "2.000000"', /采样轴/],
    ['"param_value": "8.000000"', '"param_value": "8.000001"', /序号 2 的采样坐标/],
  ] as const) {
    assert.throws(() => alignScreening(a, parseScreening(text.replace(before, after))), error);
  }
  const grid = read("sweep-grid-3u");
  assert.throws(() => alignScreening(a, parseScreening(grid)), /采样轴/);
  const gridChanged = grid.replaceAll('"520000.000000"', '"520001.000000"');
  assert.throws(() => alignScreening(parseScreening(grid), parseScreening(gridChanged)), /采样坐标/);
  assert.equal(alignScreening(a, a).groups.different.length, 0);
  const reversed = alignScreening(b, a);
  assert.equal(reversed.groups.different[0]?.a.status, "unknown");
  assert.equal(reversed.groups.different[0]?.b.status, "fail");
  const otherOrder = structuredClone(b);
  otherOrder.constraints.reverse();
  otherOrder.rows.forEach((row) => row.checks.reverse());
  assert.equal(alignScreening(a, otherOrder).groups.different.length, 1);
  // 改变数值文本，保留原有判定，验证浏览器未用阈值重判。
  const edited = parseScreening(text.replace("4.174769", "0.000001").replace("scheme-6u-dd", "=1+2"));
  const pair = alignScreening(a, edited);
  assert.equal(pair.groups.different[0]?.b.status, "unknown");
  assert.ok(pairCsv(pair, "different").includes("'=1+2"));
  assert.ok(pairMarkdown(pair, "different").includes("0.000001"));
}
