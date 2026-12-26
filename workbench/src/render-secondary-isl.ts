import { h } from "./dom.ts";
import { publishedMark } from "./parse-launch.ts";
import { publishedBoolWord } from "./parse-coverage.ts";
import { islLimitLabel, islSampleLabel, losLabel, parseISLReport } from "./parse-isl.ts";
import type { ISLCraft, ISLLink, ISLReport } from "./parse-isl.ts";
import { failedShell } from "./render-shell.ts";
import { honestyChip, noteLine, scanLine } from "./render-reading.ts";
import { blankAsMissing, publishedLocalTime, publishedQuantity } from "./render-secondary-shared.ts";

/** `#isl`：只呈现已发表的星间视线。浏览器不求解距离或地球遮挡。 */

export function islLoaded(text: string): HTMLElement {
  let report: ISLReport;
  try {
    report = parseISLReport(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "星间视线原文读不出来";
    return islFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "isl" } }, [
    h("h2", { text: "星间视线" }),
    h("p", {
      className: "card-note",
      text: "两份设计轨道在假定轨道正午的几何视线。浏览器不求解距离或地球遮挡，也不根据星历目录预测下一次建链。高度和升交点地方时 LTAN 仍是方案输入。",
    }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(report.scientificStatus)),
      honestyChip(publishedMark(report.outputMarking)),
    ]),
    h("div", { className: "isl-export-host", attrs: { id: "isl-export" } }),
    h("div", { className: "lead-trades" }, [
      islSummary(report),
      ...report.craft.map((craft) => islCraftCard(craft)),
      ...report.links.map((link) => islLinkCard(link)),
    ]),
  ]);
}

export function islFailed(message: string): HTMLElement {
  return failedShell("isl", "星间视线", message, "card-span-6");
}

function islSummary(report: ISLReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: islSampleLabel(report.sample) }),
    noteLine(publishedMark(report.psiSource)),
    h("div", { className: "scan" }, [
      scanLine("ψ", publishedQuantity(report.psiRad, report.psiUnit)),
      scanLine("地名", publishedMark(report.placeName)),
      scanLine("历元", publishedMark(report.epoch)),
      scanLine("航天器", blankAsMissing(report.spacecraftCount)),
      scanLine("视线", blankAsMissing(report.linkCount)),
      scanLine("地球半径", publishedQuantity(report.earthRadiusM, report.earthRadiusUnit)),
      scanLine("太阳赤纬", publishedQuantity(report.solarDeclinationRad, report.solarDeclinationUnit)),
      scanLine("星历目录", islLimitLabel(report.catalog)),
      scanLine("下一次建链", islLimitLabel(report.nextPass)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("sample", blankAsMissing(report.sample)),
        scanLine("psi_rad", blankAsMissing(report.psiRad)),
        scanLine("psi_source", blankAsMissing(report.psiSource)),
        scanLine("spacecraft_count", blankAsMissing(report.spacecraftCount)),
        scanLine("link_count", blankAsMissing(report.linkCount)),
        scanLine("place_name", blankAsMissing(report.placeName)),
        scanLine("epoch", blankAsMissing(report.epoch)),
        scanLine("catalog", blankAsMissing(report.catalog)),
        scanLine("next_pass", blankAsMissing(report.nextPass)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function islCraftCard(craft: ISLCraft): HTMLElement {
  const title = craft.schemeId === "" ? "缺失" : craft.schemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: title }),
    noteLine(publishedMark(craft.altitudeSource)),
    h("div", { className: "scan" }, [
      scanLine("轨道高度", publishedQuantity(craft.altitudeM, craft.altitudeUnit)),
      scanLine("升交点地方时", publishedLocalTime(craft.ltanH, craft.ltanUnit, craft.nodeKind)),
      scanLine("半长轴", publishedQuantity(craft.semiMajorAxisM, craft.semiMajorAxisUnit)),
      scanLine("倾角", publishedQuantity(craft.inclinationRad, craft.inclinationUnit)),
      scanLine("半长轴标记", publishedMark(craft.semiMajorAxisMarking)),
      scanLine("倾角标记", publishedMark(craft.inclinationMarking)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("frozen_identity", blankAsMissing(craft.frozenIdentity)),
        scanLine("altitude_m", blankAsMissing(craft.altitudeM)),
        scanLine("ltan_h", blankAsMissing(craft.ltanH)),
        scanLine("node_kind", blankAsMissing(craft.nodeKind)),
        scanLine("semi_major_axis_m", blankAsMissing(craft.semiMajorAxisM)),
        scanLine("inclination_rad", blankAsMissing(craft.inclinationRad)),
      ]),
    ]),
  ]);
}

function islLinkCard(link: ISLLink): HTMLElement {
  const from = link.fromSchemeId === "" ? "缺失" : link.fromSchemeId;
  const to = link.toSchemeId === "" ? "缺失" : link.toSchemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: losLabel(link.geometricLos) }),
    noteLine(`${from} → ${to}`),
    h("div", { className: "scan" }, [
      scanLine("距离", publishedQuantity(link.rangeM, link.rangeUnit)),
      scanLine("距离标记", publishedMark(link.rangeMarking)),
      scanLine("地球遮挡", publishedBoolWord(link.earthOcculted)),
      scanLine("视线标记", publishedMark(link.geometricLosMarking)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("from_scheme_id", blankAsMissing(link.fromSchemeId)),
        scanLine("to_scheme_id", blankAsMissing(link.toSchemeId)),
        scanLine("range_m", blankAsMissing(link.rangeM)),
        scanLine("earth_occulted", blankAsMissing(link.earthOcculted)),
        scanLine("geometric_los", blankAsMissing(link.geometricLos)),
      ]),
    ]),
  ]);
}
