import { h } from "./dom.ts";
import { fetchFixtureText } from "./load-fixture.ts";
import { briefButton, liveStatus } from "./render-compare-shared.ts";
import { parseScreening } from "./screening.ts";
import { alignScreening } from "./screening-compare.ts";
import { pairResults, singleResults } from "./render-screening-results.ts";

const examples = [
  ["pair-ltan", "3U 与 6U · 地方时对照", ["pair/sweep-3u-ltan", "pair/sweep-6u-ltan"]],
  ["pair-grid", "3U 与 6U · 高度与地方时对照", ["pair/sweep-grid-3u", "pair/sweep-grid-6u"]],
  ["scheme-3u-dd", "3U · 地方时扫频", ["scheme-3u-dd"]],
  ["grid-3u", "3U · 高度与地方时网格", ["grid-3u"]],
  ["scheme-6u-dd", "6U · 地方时扫频", ["scheme-6u-dd"]],
  ["scheme-a", "方案 A · 地方时扫频", ["scheme-a"]],
] as const;

/** 文件只在本地读取。快速切换报告时仅最后一次读取可以更新视图。 */
export function screeningCard(): HTMLElement {
  const select = h("select", { attrs: { "aria-label": "选择已筛选的示例报告" } }, [
    h("option", { text: "选择示例报告", attrs: { value: "" } }),
    ...examples.map(([value, text]) => h("option", { text, attrs: { value } })),
  ]);
  const input = h("input", { attrs: { type: "file", accept: ".json,application/json", hidden: "", multiple: "" } });
  const open = briefButton("打开本地 JSON", "screening-open");
  const feedback = liveStatus();
  const host = h("div", { attrs: { id: "screening-results", hidden: "" } });
  let revision = 0;
  async function load(read?: () => Promise<string[]>): Promise<void> {
    const current = ++revision;
    host.hidden = true;
    host.replaceChildren();
    feedback.classList.remove("mark-gap");
    feedback.textContent = read ? "正在读取报告…" : "";
    if (!read) return;
    try {
      const texts = await read();
      if (current !== revision) return;
      const [a, b] = texts.map((text, index) => {
        try {
          return parseScreening(text);
        } catch (error) {
          if (texts.length === 1 || !(error instanceof Error)) throw error;
          throw new Error((index === 0 ? "报告 A · " : "报告 B · ") + error.message, { cause: error });
        }
      });
      if (!a) throw new Error("请选择一份或两份报告。");
      host.replaceChildren(b ? pairResults(alignScreening(a, b)) : singleResults(a));
      host.hidden = false;
      feedback.textContent = (b ? "两份报告已对齐 " : "已读取 ") + a.counts.all + " 个采样点";
    } catch (error) {
      if (current !== revision) return;
      feedback.textContent = error instanceof Error ? error.message : "无法读取报告";
      feedback.classList.add("mark-gap");
    }
  }
  select.addEventListener("change", () => {
    const files = examples.find(([id]) => id === select.value)?.[2];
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
      if (files.some((file) => file.size > 2 * 1024 * 1024)) throw new Error("报告超过 2 MiB，请检查文件。");
      return Promise.all(files.map((file) => file.text()));
    });
  });
  return h("section", { className: "card card-span-6 screening", attrs: { id: "screening", "aria-labelledby": "screening-title" } }, [
    h("h2", { text: "可行域筛选", attrs: { id: "screening-title" } }),
    h("p", { className: "card-note", text: "查看 Go 已判定的采样点。选择示例，或打开一份带约束的 sweep / sweep-grid JSON。同时选两份可按读取顺序对照 A、B。文件仅在本地读取，示例阈值仅供演示。" }),
    h("div", { className: "compare-brief" }, [select, open, input, feedback]), host,
  ]);
}
