import { epochAge, relation, snapshotCsv } from "./catalog-compare.ts";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { catalogSamples, parseGP, readGP, validNorad } from "./catalog.ts";
import { queryGP } from "./catalog-query.ts";

function sample(id: string): string {
  return readFileSync(new URL("../public/fixtures/catalog/gp-catnr-" + id + ".csv", import.meta.url), "utf8");
}

export async function checkCatalogFixtures(): Promise<void> {
  for (const [id, , ref, pin] of catalogSamples) {
    const raw = sample(id);
    const data = await readGP(new TextEncoder().encode(raw).buffer, ref, id, pin);
    assert.equal(data.hash, pin);
    assert.equal(data.raw, raw);
    assert.equal(data.record.id, id);
    assert.equal(data.record.name, id === "39084" ? "LANDSAT 8" : "ISS (ZARYA)");
    assert.equal(data.record.epoch, id === "39084" ? "2026-12-26T03:54:20.443104Z" : "2026-11-25T21:53:31.475904Z");
    assert.equal(data.record.values.length, 6);
  }
}

export async function checkCatalog(): Promise<void> {
  await checkSnapshotComparison();
  const csv = sample("39084");
  assert.deepEqual(parseGP(csv).values, ["14.57113867", ".0001185", "98.2098", "67.7900", "95.7805", "264.3528"]);
  assert.equal(parseGP(csv.replace("LANDSAT 8", '"SAT, ""A"""')).name, 'SAT, "A"');
  assert.equal(parseGP(csv.replace("LANDSAT 8,2013-008A", ",")).name, "");
  for (const [before, after] of [
    ["EPOCH", "UTC"], ["39084", "0"], ["2026-12-26", "2026-02-29"], ["14.57113867", "0"],
    [".0001185", "1"], ["98.2098", "181"], ["67.7900", "360"], ["95.7805", "-1"],
    ["264.3528", "NaN"], [".3885E-4", "1e9999"], [",U,", ",S,"], ["72585", "-1"],
    ["LANDSAT 8", '"unclosed'], ["LANDSAT 8", "=cmd"], ["LANDSAT 8,", ""],
  ] as const) {
    assert.throws(() => parseGP(csv.replace(before, after)));
  }
  assert.throws(() => parseGP(csv, "25544"), /不符/);
  assert.throws(() => parseGP(csv + csv));
  assert.ok(validNorad("123456789"));
  for (const value of ["", "0", "01234", "39084&FORMAT=JSON", "1234567890", "-1"]) assert.ok(!validNorad(value));
  await assert.rejects(readGP(new ArrayBuffer(16385), "file"), /16 KiB/);
  await assert.rejects(readGP(new TextEncoder().encode(csv).buffer, "demo", "39084", "0"), /SHA-256/);

  // 替换整个传输边界，测试不访问外部目录。
  const original = globalThis.fetch;
  let calls = 0;
  try {
    globalThis.fetch = async (input, options) => {
      calls++;
      assert.equal(options?.redirect, "error");
      assert.equal(options?.credentials, "omit");
      if (String(input).includes("CATNR=1&")) return new Response(null, { status: 503 });
      assert.equal(input, "https://celestrak.org/NORAD/elements/gp.php?CATNR=39084&FORMAT=CSV");
      return new Response(csv);
    };
    await assert.rejects(queryGP("1&test"), /NORAD/);
    await assert.rejects(queryGP("1"), /503/);
    const first = await queryGP("39084");
    const again = await queryGP("39084");
    assert.equal(first.raw, csv);
    assert.equal(again.hash, first.hash);
    assert.match(again.source, /缓存于/);
    assert.equal(calls, 2);
  } finally {
    globalThis.fetch = original;
  }
}

async function checkSnapshotComparison(): Promise<void> {
  const csv = sample("39084");
  const entry = (raw: string) => readGP(new TextEncoder().encode(raw).buffer, "test");
  const a = await entry(csv);
  const b = await entry(sample("25544"));
  assert.match(relation(a, b), /不同卫星/);
  const newer = await entry(csv.replace("443104", "443105"));
  assert.match(relation(a, newer), /B 的历元较晚/);
  assert.match(relation(newer, a), /A 的历元较晚/);
  assert.match(relation(a, await entry(csv.replace("443104", "4431040"))), /同一历元/);
  assert.match(relation(a, await entry(csv.replace("2013-008A", "other"))), /冲突/);
  const now = Date.parse(a.record.epoch);
  assert.match(epochAge(a.record.epoch, now - 1), /晚于/);
  assert.match(epochAge(a.record.epoch, now + 1), /不足/);
  assert.match(epochAge(a.record.epoch, now + 90000000), /1 天 1 小时/);
  const text = snapshotCsv(a, b);
  assert.ok(text.includes("NORAD,39084,25544") && text.includes(a.hash) && text.includes(b.hash));
  assert.ok(text.includes("unverified") && text.includes("estimated") && text.includes(a.record.epoch));
  assert.ok(snapshotCsv(b, a).includes("NORAD,25544,39084"));
}
