import { h } from "./dom.ts";
import { failedShell } from "./render-shell.ts";
import type { ParsedCompare, ScreenFixture } from "./types.ts";

/** 工作区导航、模型层级、命令行注释与地影参考。只呈现已发表原文。 */

export function buildWorkspace(): {
  workspace: HTMLElement;
  caseNav: HTMLElement;
  factorNav: HTMLElement;
} {
  const caseNav = h("nav", { className: "factor-nav", attrs: { "aria-label": "命名工况" } });
  const factorNav = h("nav", { className: "factor-nav", attrs: { "aria-label": "只改一项" } });
  const workspace = h("section", { className: "card card-span-6 nav-wrap", attrs: { id: "workspace" } }, [
    h("h2", { text: "工作区" }),
    h("nav", { className: "side-nav", attrs: { "aria-label": "工作区" } }, [
      anchor("区域", "#access-region"),
      anchor("过境", "#access-pass"),
      anchor("这趟母线", "#access-bus"),
      anchor("覆盖与重访", "#coverage"),
      anchor("对照", "#compare"),
      anchor("瓦特账本", "#ledger"),
      anchor("地影能量", "#eclipse-energy"),
      anchor("温度包络", "#temperature"),
      anchor("不变的量", "#unchanged"),
      anchor("工况", "#cases"),
      anchor("只改一项", "#factors"),
      anchor("成像过境", "#access"),
      anchor("地影参考", "#reference-eclipse"),
      anchor("发射约束", "#launch"),
      anchor("导热网络", "#conductance-network"),
      anchor("星间视线", "#isl"),
      anchor("方案几何", "#geometry"),
      anchor("来源", "#provenance"),
      anchor("证据", "#evidence"),
      anchor("验证清单", "#validation"),
    ]),
    h("p", { className: "side-title", text: "工况" }),
    caseNav,
    h("p", { className: "side-title", text: "只改一项" }),
    factorNav,
  ]);
  return { workspace, caseNav, factorNav };
}

export function buildModelCard(): HTMLElement {
  return h("section", { className: "card card-span-3", attrs: { id: "model" } }, [
    h("h2", { text: "模型层级" }),
    modelRow("环境与时间", "ltan", "升交点地方时 LTAN。本屏只读。"),
    modelRow("电源与热", "只读", "光照、地影、功率裕度、温度包络、瓦特账本和地影能量来自 Go 命令行。"),
    modelRow("地影参考", "只读", "可选的 Orekit 圆锥本影记录。不是权威光照，浏览器不重算。"),
    modelRow("刚体与姿态", "演示", "成像过境只播放 Go 的本体姿态和万向架采样。不是姿态控制，也不是六自由度。"),
    modelRow("姿态控制", "后续", "不在第一切片。没有编辑或求解入口。"),
    modelRow("CCSDS 交换", "后续", "不在第一切片。没有编辑或求解入口。"),
    modelRow("精密星历", "后续", "不在第一切片。没有编辑或求解入口。"),
  ]);
}

export function buildNotesCard(fixture: ScreenFixture, compare: ParsedCompare): HTMLElement {
  return h("section", { className: "card card-span-6", attrs: { id: "notes" } }, [
    h("h2", { text: "命令行注释" }),
    h(
      "ul",
      { className: "notes" },
      compare.notes.map((note) => h("li", { text: note })),
    ),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "命令行原文" }),
      h("pre", { text: fixture.cli_text }),
    ]),
  ]);
}

export function referenceLoaded(text: string): HTMLElement {
  return h("section", { className: "card card-span-3 reading", attrs: { id: "reference-eclipse" } }, [
    h("h2", { text: "地影参考" }),
    h("div", { className: "reading-marks" }, [h("span", { className: "badge", text: "参考 / 非权威" })]),
    h("div", { className: "reference-eclipse-export-host", attrs: { id: "reference-eclipse-export" } }),
    h("pre", { text }),
  ]);
}

export function referenceFailed(message: string): HTMLElement {
  return failedShell("reference-eclipse", "地影参考", message, "card-span-3");
}

function modelRow(title: string, tag: string, detail: string): HTMLElement {
  return h("div", { className: "model-row" }, [
    h("div", { className: "model-head" }, [h("strong", { text: title }), h("span", { className: "tag", text: tag })]),
    h("small", { text: detail }),
  ]);
}

function anchor(text: string, href: string): HTMLAnchorElement {
  return h("a", { text, attrs: { href, "aria-label": text } });
}
