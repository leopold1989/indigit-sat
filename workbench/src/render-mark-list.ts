import { h } from "./dom.ts";
import { reviewKeys, reviewStates, nextTodo, type PointSession, type ReviewState } from "./point-marks.ts";
import { briefButton } from "./render-compare-shared.ts";
import type { Screening } from "./screening.ts";
import { pointTitle } from "./screening-map.ts";

type Filter = "all" | ReviewState;
const labels = { all: "全部", ...reviewStates };

export function markList(data: Screening, state: PointSession, jump: (index: number) => void) {
  const meter = h("progress", { attrs: { id: "marks-progress", "aria-label": "已复核点数" } });
  const done = h("span");
  const next = briefButton("下一待办", "marks-next");
  const list = h("div", { className: "compare-brief", attrs: { id: "marks-list" } });
  const search = h("input", { attrs: {
    id: "marks-search", type: "search", placeholder: "搜序号、坐标或备注", "aria-label": "搜索清单中的序号、坐标或备注",
  } });
  search.value = state.query;
  let target: number | undefined;
  const keys: Filter[] = ["all", ...reviewKeys];
  const buttons = keys.map((key) => {
    const button = briefButton(labels[key], "marks-filter-" + key);
    button.addEventListener("click", () => { state.filter = key; update(); });
    return button;
  });
  const controls = h("div", { className: "compare-brief", attrs: { role: "group", "aria-label": "筛选复核清单" } },
    [...buttons, search, next]);
  function update(): void {
    const { focus, marks, filter } = state;
    const counts = { all: marks.length, pending: 0, needs_data: 0, reviewed: 0 };
    for (const mark of marks) counts[mark.progress ?? "pending"]++;
    meter.max = Math.max(1, marks.length);
    meter.value = counts.reviewed;
    done.textContent = "已复核 " + counts.reviewed + " / " + counts.all;
    buttons.forEach((button, i) => {
      const key = keys[i]!;
      const text = labels[key] + " " + counts[key];
      button.textContent = text;
      button.setAttribute("aria-label", text);
      button.setAttribute("aria-pressed", String(key === filter));
    });
    const query = search.value.trim().toLowerCase();
    const matches = marks.filter(({ index, note, progress }) => {
      if (filter !== "all" && (progress ?? "pending") !== filter) return false;
      if (/^#\d+$/.test(query)) return String(index) === query.slice(1);
      return (pointTitle(data, index) + " " + note).toLowerCase().includes(query);
    });
    target = nextTodo(matches, focus)?.index;
    next.disabled = target === undefined;
    list.replaceChildren(...matches.map(({ index, note, progress }) => {
      const status = reviewStates[progress ?? "pending"];
      const button = briefButton("序号 " + index + " · " + status, "mark-" + index, pointTitle(data, index) + " · " + status);
      button.setAttribute("aria-pressed", String(focus === index));
      button.title = pointTitle(data, index) + (note ? " · " + note : "");
      button.addEventListener("click", () => jump(index));
      return button;
    }));
    if (!matches.length) list.append(h("span", { text: "没有匹配项。可切换到「全部」或清空搜索。" }));
  }
  search.addEventListener("input", () => { state.query = search.value; update(); });
  next.addEventListener("click", () => { if (target !== undefined) jump(target); });
  return { meter, done, controls, list, update };
}
