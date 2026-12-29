import { h } from "./dom.ts";
import { maxPointNote, newMarks, reviewKeys, reviewStates, undoMarks, type PointMark, type PointSession } from "./point-marks.ts";
import { bindDownload, briefButton, liveStatus } from "./render-compare-shared.ts";
import { markList } from "./render-mark-list.ts";
import type { Screening } from "./screening.ts";
import type { ScreeningPair } from "./screening-compare.ts";
import { markedExport } from "./screening-export.ts";

export function pointTools(data: Screening, pair: ScreeningPair | undefined, state: PointSession,
  cells: HTMLButtonElement[], jump: (index: number) => void) {
  const toggle = briefButton("加入待复核", "point-mark");
  const editor = h("textarea", { attrs: {
    id: "point-note", rows: "2", maxlength: String(maxPointNote), placeholder: "给此坐标写备注，建议使用方案名，交换 A/B 后备注保留。",
  } });
  const list = markList(data, state, jump);
  const title = h("strong");
  const csv = briefButton("清单 CSV", "marks-csv");
  const md = briefButton("清单 Markdown", "marks-md");
  const undo = briefButton("撤销移除", "marks-undo");
  const feedback = liveStatus();
  const tray = h("div", { className: "point-tray", attrs: { id: "point-tray" } }, [
    h("div", { className: "compare-brief" }, [title, list.meter, list.done, csv, md, undo, feedback]),
    list.controls, list.list,
    h("p", { className: "card-note", text: "点击序号定位。下一待办在匹配项中跳过已复核点。清单导出含全部标记和备注，不受搜索与筛选影响。" }),
  ]);
  let removed: PointMark | undefined;
  let active: PointMark | undefined;
  let batch = new Set<PointMark>();
  let visible: number[] = [];
  const addVisible = briefButton("加入当前分类", "marks-add");
  const undoBatch = briefButton("撤销批量加入", "marks-revert");
  const batchStatus = liveStatus();
  const bulk = h("div", { className: "compare-brief" }, [addVisible, undoBatch, batchStatus]);
  const progress = reviewKeys.map((key) => {
    const button = briefButton(reviewStates[key], "point-" + key);
    button.addEventListener("click", () => {
      if (!active || (active.progress ?? "pending") === key) return;
      active.progress = key;
      feedback.textContent = "序号 " + active.index + " · " + reviewStates[key];
      update();
      state.changed();
    });
    return button;
  });
  const workflow = h("div", { className: "compare-brief", attrs: { role: "group", "aria-label": "当前点的人工处理状态" } },
    [h("span", { text: "处理状态" }), ...progress]);

  function update(indices: number[] = visible): void {
    visible = indices;
    const { marks, focus } = state;
    active = marks.find((item) => item.index === focus);
    const label = active ? "移出清单" : "加入待复核";
    toggle.textContent = label;
    toggle.setAttribute("aria-label", label);
    editor.hidden = workflow.hidden = !active;
    progress.forEach((button, i) => button.setAttribute("aria-pressed", String((active?.progress ?? "pending") === reviewKeys[i])));
    editor.value = active?.note ?? "";
    editor.setAttribute("aria-label", "序号 " + focus + " 的复核备注，最多 " + maxPointNote + " 字");
    tray.hidden = !marks.length && !removed;
    undo.hidden = !removed;
    csv.disabled = md.disabled = !marks.length;
    title.textContent = "复核清单 · " + marks.length + " 个点";
    list.controls.hidden = list.list.hidden = !marks.length;
    list.update();
    const remaining = newMarks(marks, visible).length;
    addVisible.disabled = !remaining;
    const bulkLabel = remaining ? "批量加入当前分类 · " + remaining + " 个新点" :
      visible.length ? "此分类已全部加入" : "无可加入的点";
    addVisible.textContent = bulkLabel;
    addVisible.setAttribute("aria-label", bulkLabel);
    undoBatch.hidden = !batch.size;
    cells.forEach((cell, index) => {
      const mark = marks.find((item) => item.index === index);
      cell.classList.toggle("point-marked", Boolean(mark));
      cell.setAttribute("aria-label", cell.title + (mark ? " · " + reviewStates[mark.progress ?? "pending"] : ""));
    });
  }
  function add(items: PointMark[]): void {
    state.marks.push(...items);
    state.marks.sort((a, b) => a.index - b.index);
    removed = undefined;
    update();
    state.changed();
  }
  addVisible.addEventListener("click", () => {
    const fresh = newMarks(state.marks, visible);
    if (!fresh.length) return;
    batch = new Set(fresh);
    batchStatus.textContent = "本次加入 " + fresh.length + " 个点，已有标记保持不变。";
    feedback.textContent = "";
    add(fresh);
    undoBatch.focus({ preventScroll: true });
  });
  undoBatch.addEventListener("click", () => {
    const before = state.marks.length;
    state.marks = undoMarks(state.marks, batch);
    batch.clear();
    const count = before - state.marks.length;
    batchStatus.textContent = "撤回 " + count + " 个点，保留有备注或已处理的点。";
    update();
    if (count) state.changed();
    if (!addVisible.disabled) addVisible.focus({ preventScroll: true });
  });
  toggle.addEventListener("click", () => {
    if (state.focus === null) return;
    if (!active) {
      feedback.textContent = "已加入序号 " + state.focus;
      add([{ index: state.focus, note: "" }]);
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
    feedback.textContent = "已恢复序号 " + item.index;
    add([item]);
    jump(item.index);
  });
  editor.addEventListener("input", () => {
    if (!active) return;
    active.note = editor.value;
    list.update();
    feedback.textContent = "";
    state.changed();
  });
  bindDownload(csv, feedback, "indigit-sat-marked.csv", () => markedExport(data, pair, state.marks, "csv"), "text/csv");
  bindDownload(md, feedback, "indigit-sat-marked.md", () => markedExport(data, pair, state.marks, "md"), "text/markdown");
  return { toggle, editor, tray, bulk, workflow, update };
}
