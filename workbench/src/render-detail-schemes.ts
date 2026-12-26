import { h } from "./dom.ts";
import { displayCliNumber } from "./labels.ts";
import { isRecord } from "./json.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import type { CompareRow, ParsedCompare, ScreenFixture } from "./types.ts";

const loadTradeInspect = lazyImport(() => import("./trade-inspect.ts"));

/** `#schemes`：冻结方案卡。对照悬停按需载入，浏览器不重算高度或升交点地方时。 */

export function buildSchemesSection(fixture: ScreenFixture, compare: ParsedCompare): HTMLElement {
  return h("section", { className: "card card-span-6", attrs: { id: "schemes" } }, [
    h("h2", { text: "冻结方案" }),
    schemeCard("方案 A", fixture.scheme_a, compare.schemeA.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeA", compare.scientificStatus, compare.schemeA),
    schemeCard("方案 B", fixture.scheme_b, compare.schemeB.id, rowOf(compare, "orbit_altitude_m"), rowOf(compare, "nodal_local_time_h"), "schemeB", compare.scientificStatus, compare.schemeB),
  ]);
}

function schemeCard(
  title: string,
  scheme: unknown,
  id: string,
  altitude: CompareRow | undefined,
  ltan: CompareRow | undefined,
  side: "schemeA" | "schemeB",
  scientificStatus: string,
  identity: { frozenIdentity: string; sourceSha256: string },
): HTMLElement {
  const name = schemeName(scheme);
  const note = schemeNote(scheme);
  return h("article", { className: "scheme-card" }, [
    h("h3", { text: title }),
    h("p", { className: "scheme-name", text: `${name} · ${id}` }),
    quantityLine("轨道高度", altitude, side, scientificStatus),
    quantityLine("升交点地方时 LTAN", ltan, side, scientificStatus),
    h("p", { className: "metric-line" }, [h("span", { text: "姿态模式" }), h("strong", { text: attitudeModeText(scheme) })]),
    h("p", { className: "metric-line" }, [h("span", { text: "帆板指向" }), h("strong", { text: arrayPointingText(scheme) })]),
    h("p", { className: "metric-line" }, [h("span", { text: "蓄电池" }), h("strong", { text: batteryText(scheme) })]),
    h("p", { className: "hash", text: `冻结身份 ${identity.frozenIdentity || "未冻结"}` }),
    h("p", { className: "hash", text: `源文件 ${identity.sourceSha256 || "缺失"}` }),
    h("p", { className: "info", text: note }),
  ]);
}

function attitudeModeText(scheme: unknown): string {
  return modeTokenText(scheme, "attitude_mode");
}

function arrayPointingText(scheme: unknown): string {
  return modeTokenText(scheme, "array_pointing");
}

function modeTokenText(scheme: unknown, field: "attitude_mode" | "array_pointing"): string {
  if (!isRecord(scheme) || !isRecord(scheme.assumptions) || !isRecord(scheme.assumptions[field])) return "缺失";
  const mode = scheme.assumptions[field];
  const token = typeof mode.mode === "string" ? mode.mode : "缺失";
  const source = typeof mode.source === "string" ? mode.source : "缺失";
  return `${token} · ${source}`;
}

function batteryText(scheme: unknown): string {
  if (!isRecord(scheme) || !isRecord(scheme.assumptions) || !isRecord(scheme.assumptions.battery)) return "缺失";
  const battery = scheme.assumptions.battery;
  const capacity = isRecord(battery.energy_capacity_j) ? battery.energy_capacity_j : undefined;
  const fraction = isRecord(battery.usable_fraction) ? battery.usable_fraction : undefined;
  const efficiency = isRecord(battery.charge_discharge_efficiency) ? battery.charge_discharge_efficiency : undefined;
  const capacityValue = capacity !== undefined && typeof capacity.value === "number" ? String(capacity.value) : "缺失";
  const capacityUnit = capacity !== undefined && typeof capacity.unit === "string" ? capacity.unit : "缺失";
  const fractionValue = fraction !== undefined && typeof fraction.value === "number" ? String(fraction.value) : "缺失";
  const efficiencyValue = efficiency !== undefined && typeof efficiency.value === "number" ? String(efficiency.value) : "缺失";
  const source = capacity !== undefined && typeof capacity.source === "string" ? capacity.source : "缺失";
  return `${capacityValue} ${capacityUnit} · 可用比例 ${fractionValue} · 充放电效率 ${efficiencyValue} · ${source}`;
}

function quantityLine(label: string, row: CompareRow | undefined, side: "schemeA" | "schemeB", scientificStatus: string): HTMLElement {
  if (!row) {
    return h("p", { className: "metric-line" }, [h("span", { text: label }), h("strong", { className: "mark-gap", text: "缺失" })]);
  }
  const cell = row[side];
  const quiet = row.marking === "simulated" || row.marking === scientificStatus ? "" : row.marking;
  const line = h("p", { className: "metric-line" }, [
    h("span", { text: `${label} · ${row.unit}` }),
    h("strong", { text: displayCliNumber(cell.raw, cell.present), attrs: { title: `${cell.raw} · ${row.marking}` } }),
  ]);
  if (quiet.length > 0) line.append(h("small", { text: quiet }));
  void loadTradeInspect()
    .then((mod) => {
      mod.bindTradeInspect(line, mod.READING_KICKER, mod.singleCellInspectFacts(label, cell, row.unit));
    })
    .catch(() => undefined);
  return line;
}

function rowOf(compare: ParsedCompare, name: string): CompareRow | undefined {
  return compare.rows.find((row) => row.name === name);
}

function schemeName(value: unknown): string {
  if (typeof value === "object" && value !== null && "name" in value && typeof value.name === "string") return value.name;
  return "缺失";
}

function schemeNote(value: unknown): string {
  if (typeof value === "object" && value !== null && "note" in value && typeof value.note === "string") return value.note;
  return "";
}
