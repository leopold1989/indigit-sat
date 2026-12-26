import { h } from "./dom.ts";
import { stateLine } from "./state-line.ts";

/**
 * 工况与只改一项共用的面板辅助。只在打开 #cases / #factors 时随懒块载入。
 * 只呈现已经发表的夹具。浏览器不求解。
 */

export const OTHER_INTRO = "命令行 value 段里除温度包络以外的行。温度在上面的分区。列入 unchanged_quantities 的差值写成不变。";
export const AUXILIARY_INTRO = "命令行 auxiliary 段。辅助输出不加入账本合计。列入 unchanged_quantities 的差值写成不变。";

export type AuditPanelDatasetKey = "case" | "factor";

export function emptyPanel(id: string, labelledBy: string, datasetKey: AuditPanelDatasetKey, datasetValue: string): HTMLElement {
  const panel = h("article", { className: "factor-panel" });
  panel.id = id;
  panel.dataset[datasetKey] = datasetValue;
  panel.setAttribute("role", "tabpanel");
  panel.setAttribute("aria-labelledby", labelledBy);
  panel.tabIndex = 0;
  panel.hidden = true;
  panel.append(stateLine("待读取", "打开这一项时才读取已发表原文。", "pending"));
  return panel;
}

export function showPanel(panels: readonly HTMLElement[], datasetKey: AuditPanelDatasetKey, key: string): void {
  for (const panel of panels) {
    const on = panel.dataset[datasetKey] === key;
    panel.hidden = !on;
    if (on && panel.dataset.loaded !== "true") {
      panel.replaceChildren(stateLine("正在读取", "正在读取这一份夹具…", "loading"));
    }
  }
}

export function failPanel(panels: readonly HTMLElement[], datasetKey: AuditPanelDatasetKey, key: string, message: string): void {
  const panel = panels.find((item) => item.dataset[datasetKey] === key);
  if (panel === undefined) return;
  delete panel.dataset.loaded;
  panel.replaceChildren(
    stateLine("读取失败", message, "error"),
    h("p", { className: "card-note", text: "这一份夹具没有载入，没有写出替代内容。" }),
  );
}
