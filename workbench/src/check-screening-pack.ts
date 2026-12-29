import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { readScreeningPack } from "./screening-pack.ts";
import { parseScreening } from "./screening.ts";

function sha(raw: string): string {
  return "sha256:" + createHash("sha256").update(raw).digest("hex");
}

export async function checkScreeningPack(): Promise<void> {
  const sources = new Map<string, { scheme_id: string; frozen_identity: string; source_sha256: string }>();
  const files = ["sweep-3u-ltan", "sweep-grid-6u", "sweep-6u-ltan", "sweep-grid-3u", "checks-3u"].map((id) => {
    const name = id + ".json";
    const raw = readFileSync(new URL("../public/fixtures/screening/pair/" + name, import.meta.url), "utf8");
    const { report } = parseScreening(raw);
    sources.set(report.baseline_id, {
      scheme_id: report.baseline_id, frozen_identity: report.baseline_frozen_identity, source_sha256: report.baseline_source_sha256,
    });
    return new File([raw], name);
  });
  const doc = {
    title: "复核", spec_sha256: sha("spec"), schemes: [...sources.values()],
    honesty: parseScreening(await files[0]!.text()).report.honesty,
    artifacts: await Promise.all(files.map(async (file) => ({
      name: file.name, bytes: file.size, sha256: sha(await file.text()),
    }))),
  };
  const manifest = (updates: Record<string, unknown> = {}) => new File([JSON.stringify({ ...doc, ...updates })], "manifest.json");
  const pack = await readScreeningPack([manifest(), ...files.toReversed()]);
  assert.equal(pack.count, 5);
  assert.deepEqual(pack.groups.map((g) => g.map((f) => f.name)), [
    ["sweep-3u-ltan.json", "sweep-6u-ltan.json"], ["sweep-grid-6u.json", "sweep-grid-3u.json"], ["checks-3u.json"],
  ]);
  assert.equal(pack.groups[0]![0]!.raw, await files[0]!.text());
  await assert.rejects(readScreeningPack(files), /manifest.json/);
  await assert.rejects(readScreeningPack([manifest(), ...files.slice(1)]), /缺失/);
  await assert.rejects(readScreeningPack([manifest(), ...files, files[0]!]), /重名/);
  await assert.rejects(readScreeningPack([manifest(), ...files, new File([""], "extra")]), /清单外/);
  await assert.rejects(readScreeningPack([manifest({ schemes: doc.schemes.slice(1) }), ...files]), /方案身份/);
  await assert.rejects(readScreeningPack([manifest({ honesty: { ...doc.honesty, stage_f: "met" } }), ...files]), /科学状态/);
  await assert.rejects(readScreeningPack([manifest({ artifacts: [{ ...doc.artifacts[0], name: "../a" }] }), ...files]), /文件名/);
  await assert.rejects(readScreeningPack([manifest(), ...files.slice(1), new File([""], files[0]!.name)]), /字节数/);
  const tampered = (await files[0]!.text()).replace("scheme-3u-dd", "scheme-6u-dd");
  await assert.rejects(readScreeningPack([manifest(), ...files.slice(1), new File([tampered], files[0]!.name)]), /SHA-256/);
  const invalid = (await files[0]!.text()).replace('"unverified"', '"verified"');
  const artifact = { name: "bad.json", bytes: Buffer.byteLength(invalid), sha256: sha(invalid) };
  await assert.rejects(readScreeningPack([manifest({ artifacts: [artifact] }), new File([invalid], artifact.name)]), /科学状态/);
}
