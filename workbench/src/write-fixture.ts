import { copyFileSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { CASE_EXPORT_FILES, FACTOR_EXPORT_FILES } from "./export-view.ts";
import { DISPLAY_FIXTURE_NOTICE, FIXTURE_COMMANDS } from "./labels.ts";
import { parseCompare } from "./parse-compare.ts";
import { CASE_VIEWS, FACTOR_VIEWS } from "./partition.ts";
import type { CaseKey, FactorKey } from "./partition.ts";
import type { CaseFixture, DisplayFixture, FactorFixture } from "./types.ts";

const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
const fixtures = join(workbench, "public", "fixtures");
const repo = dirname(workbench);

function readCompare(file: string): FactorFixture {
  const cli_text = readFileSync(join(fixtures, file), "utf8");
  return { cli_text, compare: parseCompare(cli_text) };
}

const cliText = readFileSync(join(fixtures, "compare.txt"), "utf8");
const exportA = readFileSync(join(fixtures, "export-a.txt"), "utf8");
const exportB = readFileSync(join(fixtures, "export-b.txt"), "utf8");
const schemeAText = readFileSync(join(repo, "configs", "schemes", "scheme-a.json"), "utf8");
const schemeBText = readFileSync(join(repo, "configs", "schemes", "scheme-b.json"), "utf8");

const factors = Object.fromEntries(
  FACTOR_VIEWS.map((view) => [view.key, readCompare(FACTOR_EXPORT_FILES[view.key])]),
) as Record<FactorKey, FactorFixture>;
const cases = Object.fromEntries(
  CASE_VIEWS.map((view) => [view.key, readCompare(CASE_EXPORT_FILES[view.key])]),
) as Record<CaseKey, CaseFixture>;

const fixture: DisplayFixture = {
  fixture: {
    role: "display_fixture",
    label: "模拟/未验证显示夹具",
    not_measured_data: true,
    not_validation_reference: true,
    scientific_status: "unverified",
    notice: DISPLAY_FIXTURE_NOTICE,
  },
  commands: [...FIXTURE_COMMANDS],
  cli_text: cliText,
  export_gltf: { scheme_a: exportA, scheme_b: exportB },
  gltf: { scheme_a: "fixtures/scheme-a.gltf", scheme_b: "fixtures/scheme-b.gltf" },
  compare: parseCompare(cliText),
  scheme_a: JSON.parse(schemeAText) as unknown,
  scheme_b: JSON.parse(schemeBText) as unknown,
  scheme_a_text: schemeAText,
  scheme_b_text: schemeBText,
  factors,
  cases,
};

const out = join(fixtures, "compare.json");
writeFileSync(out, `${JSON.stringify(fixture, null, 2)}\n`);
copyFileSync(join(repo, "configs", "schemes", "scheme-a.json"), join(fixtures, "scheme-a.json"));
copyFileSync(join(repo, "configs", "schemes", "scheme-b.json"), join(fixtures, "scheme-b.json"));
console.log(out);
