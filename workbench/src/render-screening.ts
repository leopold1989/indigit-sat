import { emptyPoints, type PointSession } from "./point-marks.ts";
import { h } from "./dom.ts";
import { fetchFixtureText } from "./load-fixture.ts";
import { briefButton, liveStatus } from "./render-compare-shared.ts";
import { maxReportBytes, parseSelection, type Selection, type SelectionView } from "./screening-selection.ts";
import { pairResults, singleResults } from "./render-screening-results.ts";
import { screeningExamples } from "./screening-examples.ts";

/** 文件只在本地读取。快速切换报告时仅最后一次读取可以更新视图。 */
export function screeningCard(changed: () => void) {
  const select = h("select", { attrs: { "aria-label": "选择已筛选的示例报告" } }, [
    h("option", { text: "选择示例报告", attrs: { value: "" } }),
    ...screeningExamples.map(([value, text]) => h("option", { text, attrs: { value } })),
  ]);
  const input = h("input", { attrs: { type: "file", accept: ".json,application/json", hidden: "", multiple: "" } });
  const open = briefButton("打开本地 JSON", "screening-open");
  const feedback = liveStatus();
  const host = h("div", { attrs: { id: "screening-results", hidden: "" } });
  const swap = briefButton("交换 A/B", "screening-swap");
  swap.hidden = true;
  let revision = 0;
  const state: PointSession = { ...emptyPoints(), changed };
  let reports: string[] = [];
  let view: SelectionView = "all";
  function choose(key: SelectionView): void {
    if (view === key) return;
    view = key;
    changed();
  }
  function display(texts: string[], parsed: Selection): void {
    reports = texts;
    view = parsed.view;
    feedback.classList.remove("mark-gap");
    host.hidden = parsed.kind === "empty";
    swap.hidden = parsed.kind !== "pair";
    if (parsed.kind === "empty") {
      host.replaceChildren();
      feedback.textContent = "";
    } else if (parsed.kind === "single") {
      host.replaceChildren(singleResults(parsed.data, parsed.view, choose, state));
      feedback.textContent = "已读取 " + parsed.data.counts.all + " 个采样点";
    } else {
      host.replaceChildren(pairResults(parsed.data, parsed.view, choose, state));
      feedback.textContent = "两份报告已对齐 " + parsed.data.groups.all.length + " 个采样点";
    }
    changed();
  }
  function restore(texts: string[], parsed: Selection): void {
    revision++;
    select.value = "";
    Object.assign(state, emptyPoints());
    display(texts, parsed);
  }
  swap.addEventListener("click", () => {
    const reversed = reports.toReversed();
    display(reversed, parseSelection(reversed, view));
  });
  async function load(read?: () => Promise<string[]>): Promise<void> {
    const current = ++revision;
    Object.assign(state, emptyPoints());
    display([], { kind: "empty", view: "all" });
    if (!read) return;
    feedback.textContent = "正在读取报告…";
    try {
      const texts = await read();
      if (current === revision) display(texts, parseSelection(texts, "all"));
    } catch (error) {
      if (current !== revision) return;
      feedback.textContent = error instanceof Error ? error.message : "无法读取报告";
      feedback.classList.add("mark-gap");
    }
  }
  select.addEventListener("change", () => {
    const files = screeningExamples.find(([id]) => id === select.value)?.[2];
    void load(files ? () => Promise.all(files.map((file) => fetchFixtureText("fixtures/screening/" + file + ".json"))) : undefined);
  });
  open.addEventListener("click", () => input.click());
  input.addEventListener("change", () => {
    const files = Array.from(input.files ?? []);
    if (!files.length) return;
    input.value = "";
    select.value = "";
    void load(async () => {
      if (files.length > 2) throw new Error("请选择一份或两份报告。");
      if (files.some((file) => file.size > maxReportBytes)) throw new Error("报告超过 2 MiB，请检查文件。");
      return Promise.all(files.map((file) => file.text()));
    });
  });
  const root = h("section", { className: "card card-span-6 screening", attrs: { id: "screening", "aria-labelledby": "screening-title" } }, [
    h("h2", { text: "可行域筛选", attrs: { id: "screening-title" } }),
    h("p", { className: "card-note", text: "查看 Go 已判定的采样点。选择示例，或打开一份带约束的 sweep / sweep-grid JSON。同时选两份可按读取顺序对照 A、B。文件仅在本地读取，示例阈值仅供演示。" }),
    h("div", { className: "compare-brief" }, [select, open, input, swap, feedback]), host,
  ]);
  return { root, restore, read: () => ({ reports, view }) };
}
