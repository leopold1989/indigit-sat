import { h } from "./dom.ts";
import { displayCliNumber } from "./labels.ts";
import {
  agreementLabel,
  consistencyLabel,
  disagreementLabel,
  parseLaunchReports,
  publishedMark,
} from "./parse-launch.ts";
import type { LaunchReport } from "./parse-launch.ts";
import { failedShell } from "./render-shell.ts";
import { noteLine, scanLine } from "./render-reading.ts";
import { blankAsMissing, publishedLocalTime, publishedQuantity, readingMarks } from "./render-secondary-shared.ts";

/** `#launch`：只呈现已发表的发射约束。浏览器不求解运载。 */

export function launchLoaded(text: string): HTMLElement {
  let reports: LaunchReport[];
  try {
    reports = parseLaunchReports(text);
  } catch (error) {
    const message = error instanceof Error ? error.message : "发射约束原文读不出来";
    return launchFailed(message);
  }
  const first = reports[0];
  return h("section", { className: "card card-span-6 reading", attrs: { id: "launch" } }, [
    h("h2", { text: "发射约束" }),
    h("p", {
      className: "card-note",
      text: "已发表的质量、包络和入轨假定。浏览器不求解运载能力，不重算入轨，也不改写轨道高度或升交点地方时 LTAN。这不是火箭飞行，也不是运载选型。",
    }),
    readingMarks(first?.scientificStatus ?? "", first?.outputMarking ?? ""),
    h("div", { className: "launch-export-host", attrs: { id: "launch-export" } }),
    h("div", { className: "lead-trades" }, reports.map((report) => launchCard(report))),
  ]);
}

export function launchFailed(message: string): HTMLElement {
  return failedShell("launch", "发射约束", message, "card-span-6");
}

function launchCard(report: LaunchReport): HTMLElement {
  return h("article", { className: "card lead-card" }, [
    h("h2", { text: consistencyLabel(report.consistency) }),
    noteLine(report.schemeId === "" ? "缺失" : report.schemeId),
    h("div", { className: "scan" }, [
      scanLine("质量", publishedQuantity(report.massKg, report.massUnit)),
      scanLine("包络", publishedEnvelope(report)),
      scanLine("入轨高度", publishedQuantity(report.injectionAltitudeM, report.injectionAltitudeUnit)),
      scanLine("入轨升交点地方时", publishedLocalTime(report.injectionLtanH, report.injectionLtanUnit, report.injectionNodeKind)),
      scanLine("方案轨道高度", publishedQuantity(report.schemeAltitudeM, report.schemeAltitudeUnit)),
      scanLine("方案升交点地方时", publishedLocalTime(report.schemeLtanH, report.schemeLtanUnit, report.schemeNodeKind)),
      scanLine("高度对照", agreementLabel(report.altitudeAgreement)),
      scanLine("LTAN 对照", agreementLabel(report.ltanAgreement)),
      scanLine("不一致项", disagreementLabel(report.disagreement)),
      scanLine("来源", `质量 ${publishedMark(report.massSource)} · 包络 ${publishedMark(report.envelopeSource)} · 入轨 ${publishedMark(report.injectionAltitudeSource)}`),
      scanLine("质量、质心、惯量", publishedMark(report.massProperties)),
      scanLine("能量账", publishedMark(report.energyLedger)),
      scanLine("方案轨道", publishedMark(report.orbitInputs)),
      scanLine("授权因素", publishedMark(report.authorizedFactors)),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "合同字段" }),
      h("div", { className: "scan" }, [
        scanLine("injection_consistency", blankAsMissing(report.consistency)),
        scanLine("altitude_agreement", blankAsMissing(report.altitudeAgreement)),
        scanLine("ltan_agreement", blankAsMissing(report.ltanAgreement)),
        scanLine("disagreement", blankAsMissing(report.disagreement)),
        scanLine("mass_source", blankAsMissing(report.massSource)),
        scanLine("scientific_status", blankAsMissing(report.scientificStatus)),
        scanLine("output_marking", blankAsMissing(report.outputMarking)),
      ]),
    ]),
  ]);
}

/** 三条已发表边长并列显示，不计算体积。 */
function publishedEnvelope(report: LaunchReport): string {
  if (report.envelopeXM === "" || report.envelopeYM === "" || report.envelopeZM === "" || report.envelopeUnit === "") return "缺失";
  return `${displayCliNumber(report.envelopeXM, true)} × ${displayCliNumber(report.envelopeYM, true)} × ${displayCliNumber(report.envelopeZM, true)} ${report.envelopeUnit}`;
}
