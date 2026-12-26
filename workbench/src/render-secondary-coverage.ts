import { h } from "./dom.ts";
import { publishedMark } from "./parse-launch.ts";
import { coverageLabel, parseCoverageReport, publishedBoolWord, publishedInterval } from "./parse-coverage.ts";
import type { CoverageReport, CoverageScheme } from "./parse-coverage.ts";
import { failedShell } from "./render-shell.ts";
import { honestyChip, noteLine, scanLine } from "./render-reading.ts";
import { blankAsMissing, publishedLocalTime, publishedQuantity } from "./render-secondary-shared.ts";

/** `#coverage`：只呈现已发表的覆盖与重访。浏览器不求解覆盖。 */

export function coverageLoaded(text: string): HTMLElement {
  let report: CoverageReport;
  try {
    report = parseCoverageReport(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "覆盖与重访原文读不出来";
    return coverageFailed(message);
  }
  return h("section", { className: "card card-span-6 reading", attrs: { id: "coverage" } }, [
    h("h2", { text: "覆盖与重访" }),
    h("p", {
      className: "card-note",
      text: "同一假定区域上已经发表的几何覆盖。浏览器不求解覆盖，不重算重访，也不根据星历目录预测下一次过境。高度和升交点地方时 LTAN 仍是方案输入。",
    }),
    h("div", { className: "reading-marks" }, [
      honestyChip(publishedMark(report.scientificStatus)),
      honestyChip(publishedMark(report.outputMarking)),
    ]),
    h("div", { className: "coverage-export-host", attrs: { id: "coverage-export" } }),
    h("div", { className: "lead-trades" }, [coverageSummary(report), ...report.schemes.map((scheme) => coverageSchemeCard(scheme))]),
  ]);
}

export function coverageFailed(message: string): HTMLElement {
  return failedShell("coverage", "覆盖与重访", message, "card-span-6");
}

function coverageSummary(report: CoverageReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: "同一假定区域" }),
    noteLine(publishedBoolWord(report.sameTarget)),
    h("div", { className: "scan" }, [
      scanLine("沿轨角", publishedQuantity(report.targetOrbitAngleRad, report.targetOrbitAngleUnit)),
      scanLine("跨轨角", publishedQuantity(report.targetCrossTrackRad, report.targetCrossTrackUnit)),
      scanLine("已发表访问", blankAsMissing(report.publishedAccessCount)),
      scanLine("几何覆盖", blankAsMissing(report.coverageCount)),
      scanLine("重访间隔", publishedInterval(report.revisitIntervalS, report.revisitIntervalUnit)),
      scanLine("地名", publishedMark(report.placeName)),
      scanLine("历元", publishedMark(report.epoch)),
      scanLine("目标来源", publishedMark(report.targetOrbitAngleSource)),
      scanLine("重访来源", publishedMark(report.revisitIntervalSource)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("same_target", blankAsMissing(report.sameTarget)),
        scanLine("coverage_count", blankAsMissing(report.coverageCount)),
        scanLine("revisit_interval_s", blankAsMissing(report.revisitIntervalS)),
        scanLine("place_name", blankAsMissing(report.placeName)),
        scanLine("epoch", blankAsMissing(report.epoch)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

function coverageSchemeCard(scheme: CoverageScheme): HTMLElement {
  const title = scheme.schemeId === "" ? "缺失" : scheme.schemeId;
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: title }),
    noteLine(scheme.lightingLabel === "" ? "缺失" : scheme.lightingLabel),
    h("div", { className: "scan" }, [
      scanLine("访问", blankAsMissing(scheme.accessId)),
      scanLine("几何覆盖", coverageLabel(scheme.coverage)),
      scanLine("几何可达", publishedBoolWord(scheme.geometryReachable)),
      scanLine("光照差", publishedBoolWord(scheme.lightingPoor)),
      scanLine("目标太阳高度", publishedQuantity(scheme.sunElevationRad, scheme.sunElevationUnit)),
      scanLine("太阳高度标记", publishedMark(scheme.sunElevationMarking)),
      scanLine("轨道高度", publishedQuantity(scheme.altitudeM, scheme.altitudeUnit)),
      scanLine("升交点地方时", publishedLocalTime(scheme.ltanH, scheme.ltanUnit, scheme.nodeKind)),
      scanLine("高度来源", publishedMark(scheme.altitudeSource)),
      scanLine("访问来源", publishedMark(scheme.accessSource)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("coverage", blankAsMissing(scheme.coverage)),
        scanLine("geometry_reachable", blankAsMissing(scheme.geometryReachable)),
        scanLine("lighting_verdict", blankAsMissing(scheme.lightingVerdict)),
        scanLine("lighting_poor", blankAsMissing(scheme.lightingPoor)),
      ]),
    ]),
  ]);
}
