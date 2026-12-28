import { h } from "./dom.ts";
import { maxPointNote, type PointMark, type PointSession } from "./point-marks.ts";
import { bindDownload, briefButton, liveStatus } from "./render-compare-shared.ts";
import type { Screening } from "./screening.ts";
import type { ScreeningPair } from "./screening-compare.ts";
import { markedExport } from "./screening-export.ts";
import { pointTitle } from "./screening-map.ts";

export function pointTools(data: Screening, pair: ScreeningPair | undefined, state: PointSession,
  cells: HTMLButtonElement[], jump: (index: number) => void) {
  const toggle = briefButton("加入待复核", "point-mark");
  const editor = h("textarea", { attrs: {
    id: "point-note", rows: "2", maxlength: String(maxPointNote), placeholder: "给此坐标写备注，建议使用方案名，交换 A/B 后备注保留。",
  } });
  const title = h("strong");
  const list = h("div", { className: "compare-brief" });
  const csv = briefButton("清单 CSV", "marks-csv");
  const md = briefButton("清单 Markdown", "marks-md");
  const undo = briefButton("撤销移除", "marks-undo");
  const feedback = liveStatus();
  const tray = h("div", { className: "point-tray", attrs: { id: "point-tray" } }, [
    h("div", { className: "compare-brief" }, [title, csv, md, undo, feedback]),
    list, h("p", { className: "card-note", text: "清单包含所有分类的标记点。点击序号定位，必要时会切回「全部」。" }),
  ]);
  let removed: PointMark | undefined;
  let active: PointMark | undefined;

  function update(): void {
    const { marks, focus } = state;
    active = marks.find((item) => item.index === focus);
    const label = active ? "移出待复核" : "加入待复核";
    toggle.textContent = label;
    toggle.setAttribute("aria-label", label);
    editor.hidden = !active;
    editor.value = active?.note ?? "";
    editor.setAttribute("aria-label", "序号 " + focus + " 的复核备注，最多 " + maxPointNote + " 字");
    tray.hidden = !marks.length && !removed;
    undo.hidden = !removed;
    csv.disabled = md.disabled = !marks.length;
    title.textContent = "待复核清单 · " + marks.length + " 个点";
    list.hidden = !marks.length;
    list.replaceChildren(...marks.map(({ index, note }) => {
      const button = briefButton("序号 " + index, "mark-" + index, pointTitle(data, index));
      button.setAttribute("aria-pressed", String(focus === index));
      button.title = pointTitle(data, index) + (note ? " · " + note : "");
      button.addEventListener("click", () => jump(index));
      return button;
    }));
    cells.forEach((cell, index) => {
      const marked = marks.some((item) => item.index === index);
      cell.classList.toggle("point-marked", marked);
      cell.setAttribute("aria-label", cell.title + (marked ? " · 待复核" : ""));
    });
  }
  function add(item: PointMark): void {
    state.marks.push(item);
    state.marks.sort((a, b) => a.index - b.index);
    removed = undefined;
    feedback.textContent = "已加入序号 " + item.index;
    update();
    state.changed();
  }
  toggle.addEventListener("click", () => {
    if (state.focus === null) return;
    if (!active) {
      add({ index: state.focus, note: "" });
      return;
    }
    removed = active;
    state.marks.splice(state.marks.indexOf(active), 1);
    feedback.textContent = "已移除序号 " + removed.index;
    update();
    state.changed();
  });
  undo.addEventListener("click", () => {
    if (!removed) return;
    const item = removed;
    add(item);
    jump(item.index);
  });
  editor.addEventListener("input", () => {
    if (!active) return;
    active.note = editor.value;
    const button = list.querySelector<HTMLButtonElement>("#mark-" + active.index);
    if (button) button.title = pointTitle(data, active.index) + " · " + active.note;
    feedback.textContent = "";
    state.changed();
  });
  bindDownload(csv, feedback, "indigit-sat-marked.csv", () => markedExport(data, pair, state.marks, "csv"), "text/csv");
  bindDownload(md, feedback, "indigit-sat-marked.md", () => markedExport(data, pair, state.marks, "md"), "text/markdown");
  return { toggle, editor, tray, update };
}
