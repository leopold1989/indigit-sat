import { packBrowser } from "./render-screening-pack.ts";
import { emptyPoints, type PointReview, type PointSession } from "./point-marks.ts";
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
  const pending = h("div", { className: "screen-rules", attrs: { id: "screening-replace", hidden: "" } });
  let loadedExample = "";
  let revision = 0;
  const state: PointSession = { ...emptyPoints(), changed, filter: "all", query: "" };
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
  function clearPending(): void {
    pending.replaceChildren();
    pending.hidden = true;
  }
  function restore(texts: string[], parsed: Selection, points: PointReview, example = ""): void {
    revision++;
    clearPending();
    select.value = loadedExample = example;
    state.filter = "all";
    state.query = "";
    state.marks = points.marks;
    state.focus = points.focus;
    display(texts, parsed);
  }
  swap.addEventListener("click", () => {
    revision++;
    clearPending();
    select.value = loadedExample;
    const reversed = reports.toReversed();
    display(reversed, parseSelection(reversed, view));
  });

  function confirmReplacement(texts: string[], parsed: Selection, example: string): void {
    const accept = briefButton(texts.length ? "替换报告并清空清单" : "清空报告和清单", "screening-accept");
    const cancel = briefButton("保留当前报告", "screening-cancel");
    const target = parsed.kind === "pair" ? parsed.data.a.report.baseline_id + " ↔ " + parsed.data.b.report.baseline_id :
      parsed.kind === "single" ? parsed.data.report.baseline_id : "清空报告";
    accept.addEventListener("click", () => {
      restore(texts, parsed, emptyPoints(), example);
      select.focus();
    });
    cancel.addEventListener("click", () => {
      clearPending();
      feedback.textContent = "已保留原报告与清单。";
      select.focus();
    });
    pending.replaceChildren(
      h("p", { text: target + "。继续将移除原报告的标记和逐点备注。如需留存，请先下载复核文件。" }),
      h("div", { className: "compare-brief" }, [cancel, accept]),
    );
    feedback.textContent = "仍在显示原报告。";
    pending.hidden = false;
    cancel.focus();
  }

  async function load(read?: () => Promise<string[]>): Promise<void> {
    const current = ++revision;
    const example = select.value;
    clearPending();
    if (state.marks.length) select.value = loadedExample;
    else {
      loadedExample = "";
      Object.assign(state, emptyPoints());
      display([], { kind: "empty", view: "all" });
    }
    feedback.classList.remove("mark-gap");
    feedback.textContent = "正在读取报告…";
    try {
      const texts = read ? await read() : [];
      if (current !== revision) return;
      const parsed = parseSelection(texts, "all");
      if (state.marks.length) {
        if (texts.length === reports.length && texts.every((text, i) => text === reports[i])) {
          feedback.textContent = "报告相同，保留原清单。";
        } else {
          confirmReplacement(texts, parsed, example);
        }
      } else {
        restore(texts, parsed, emptyPoints(), example);
      }
    } catch (error) {
      if (current !== revision) return;
      select.value = loadedExample;
      feedback.textContent = (error instanceof Error ? error.message : "无法读取报告") +
        (state.marks.length ? " 原报告与清单未变。" : "");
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
  const pack = packBrowser((texts) => {
    select.value = "";
    void load(() => Promise.resolve(texts)).then(() => {
      if (pending.hidden) {
        pack.open = false;
        select.focus();
      }
    });
  });
  const root = h("section", { className: "card card-span-6 screening", attrs: { id: "screening", "aria-labelledby": "screening-title" } }, [
    h("h2", { text: "可行域筛选", attrs: { id: "screening-title" } }),
    h("p", { className: "card-note", text: "查看 Go 已判定的采样点。选择示例，或打开一份带约束的 sweep / sweep-grid JSON。同时选两份可按读取顺序对照 A、B。文件仅在本地读取，示例阈值仅供演示。" }),
    h("div", { className: "compare-brief" }, [select, open, input, swap, feedback]), pack, pending, host,
  ]);
  return { root, restore, read: () => ({ reports, view, points: { marks: state.marks, focus: state.focus } }) };
}
