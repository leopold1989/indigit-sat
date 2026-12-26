/* eslint-disable */
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

/**
 * 工作台 check-unit 共享夹具路径、断言收集与 CSV 行拆分。
 */
export const workbench = dirname(dirname(fileURLToPath(import.meta.url)));
export const fixtures = join(workbench, "public", "fixtures");
export const errors: string[] = [];

export function expect(condition: boolean, message: string): void {
  if (!condition) errors.push(message);
}

export function splitCsvLine(line: string): string[] {
  const cells: string[] = [];
  let current = "";
  let quoted = false;
  for (let i = 0; i < line.length; i += 1) {
    const ch = line[i];
    if (quoted) {
      if (ch === "\"") {
        if (line[i + 1] === "\"") {
          current += "\"";
          i += 1;
        } else {
          quoted = false;
        }
      } else {
        current += ch;
      }
      continue;
    }
    if (ch === "\"") {
      quoted = true;
      continue;
    }
    if (ch === ",") {
      cells.push(current);
      current = "";
      continue;
    }
    current += ch;
  }
  cells.push(current);
  return cells;
}

export const SCHEME_A_ID = "sha256:ddc56dd71879f9e3e7366edd89551046b5faa0aabda2c12b67f8a0a829383b92";
export const SCHEME_B_ID = "sha256:fef0b5fbd514a69f8562859248cc95757e1dfce6017e188636bec82f9596793f";


// eslint-disable-next-line @typescript-eslint/no-explicit-any
export type CheckUnitContext = Record<string, any>;

export function createCheckUnitContext(): CheckUnitContext { return {}; }

export function finishCheckUnit(): void {
if (errors.length > 0) {
  for (const error of errors) console.error(error);
  process.exit(1);
}

console.log("unit checks ok: compare brief, factor filter, batch-compare export, batch-compare sort/row focus/column view/extrema, sweep export, sweep point focus/detail/markdown, sweep-grid parse/matrix/csv/normalize/detail/crosshair/markdown/copy, full engineering brief, sweep trend charts, provenance summary, three lazy load, compare lazy load, WebGL fallback, shortcut help, compare focus, metric copy, table scroll, factor filter summary, factors export, access export, access-view-math, round49 main split, render-audit-views facade, round50 conductance-network-export split, round51 render-compare split, round52 secondary and detail view split, round53 stage2 workbench split, cases export, geometry export, provenance export, launch export, coverage export, isl export, reference-eclipse export, validation export, conductance-network export, shared summary export format, shared summary export bar, lazy export bind, view hash, viewport reset, scheme input diff, batch pair diff, compare delta markdown and honesty notes");
}
