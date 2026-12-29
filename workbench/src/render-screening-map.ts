import type { PointSession } from "./point-marks.ts";
import { pointTools } from "./render-point-marks.ts";
import type { ScreeningPair } from "./screening-compare.ts";
import { h } from "./dom.ts";
import { briefButton } from "./render-compare-shared.ts";
import { reason, statuses, type ScreenedPoint, type Screening } from "./screening.ts";
import { label, movePoint, pointTitle, shown } from "./screening-map.ts";

function chip(row: ScreenedPoint): HTMLElement {
  const short = { pass: "通过", fail: "未过", unknown: "缺项" };
  return h("span", { className: "verdict-" + row.status, text: short[row.status] });
}

function summary(row: ScreenedPoint, name: string): HTMLElement {
  const p = row.point;
  const value = (text: string, unit: string) => text === "missing" ? "缺失" : shown(text) + unit;
  return h("div", { className: "point-side" }, [
    h("strong", { text: name + " · " + statuses[row.status], className: "screen-" + row.status }),
    h("p", { text: reason(row) }),
    h("p", { className: "card-note", text: "裕度 " + value(p.power_margin_w, " W") +
      " · 最低 " + value(p.temp_min_c, " °C") + " · 最高 " + value(p.temp_max_c, " °C") }),
  ]);
}

export function screeningMap(data: Screening, pair: ScreeningPair | undefined, table: HTMLElement,
  state: PointSession, showAll: () => void) {
  const other = pair?.b;
  const { report } = data;
  const grid = "x_steps" in report;
  const columns = grid ? report.x_steps : data.rows.length;
  const axes = grid ? "横轴 " + label(report.x_param) + " · 纵轴 " + label(report.y_param) : label(report.param);
  const matrix = h("div", { className: "point-matrix", attrs: { role: "group", "aria-label": "采样图 · " + axes } });
  matrix.style.gridTemplateColumns = (grid ? "minmax(3rem, auto) " : "") +
    "repeat(" + columns + ", minmax(" + (other ? "5.5rem" : "4.5rem") + ", 1fr))";
  const detail = h("div", { className: "point-detail", attrs: { id: "point-detail", "aria-live": "polite" } });
  const locate = briefButton("查看表格行", "point-locate");
  const actions = h("div", { className: "compare-brief" }, [locate]);
  const frame = h("div", { className: "point-scroll" }, [matrix]);
  let selected = state.focus ?? -1;
  let visible: number[] = [];
  if (grid) matrix.append(h("span"));
  const x = grid ? report.x_values : report.points.map((p) => p.param_value);
  matrix.append(...x.map((value) => h("span", { text: shown(value), className: "point-axis" })));
  const cells = data.rows.map((row, i) => {
    if (grid && i % columns === 0) matrix.append(h("span", {
      text: shown(report.y_values[i / columns]!), className: "point-axis point-y",
    }));
    const second = other?.rows[i];
    const verdict = second ? "A " + statuses[row.status] + "，B " + statuses[second.status] : statuses[row.status];
    const title = pointTitle(data, i) + " · " + verdict;
    const cell = h("button", { className: "point-cell", attrs: {
      id: "point-cell-" + i, type: "button", "aria-label": title, title, "aria-controls": "point-detail",
    } }, [chip(row), ...(second ? [chip(second)] : [])]);
    cell.addEventListener("click", () => select(i));
    cell.addEventListener("keydown", (event) => {
      if (event.altKey || event.metaKey || event.ctrlKey) return;
      const next = movePoint(event.key, i, columns, visible);
      if (next === undefined) return;
      event.preventDefault();
      select(next);
      cells[next]!.focus();
    });
    matrix.append(cell);
    return cell;
  });

  const tools = pointTools(data, pair, state, cells, (index) => {
    if (!visible.includes(index)) showAll();
    select(index);
    cells[index]!.focus();
  });
  actions.prepend(tools.toggle);
  function currentRow(): HTMLElement | null {
    return table.querySelector('[data-screening-index="' + selected + '"]');
  }
  locate.addEventListener("click", () => {
    const row = currentRow();
    if (!row) return;
    row.tabIndex = -1;
    row.focus({ preventScroll: true });
    row.scrollIntoView({ block: "center", inline: "nearest" });
  });

  function reveal(): void {
    const cell = cells[selected];
    if (!cell) return;
    if (cell.offsetLeft < frame.scrollLeft + (grid ? 44 : 0) || cell.offsetLeft + cell.offsetWidth > frame.scrollLeft + frame.clientWidth) {
      frame.scrollLeft = cell.offsetLeft - (frame.clientWidth - cell.offsetWidth) / 2;
    }
    if (cell.offsetTop < frame.scrollTop + 22 || cell.offsetTop + cell.offsetHeight > frame.scrollTop + frame.clientHeight) {
      frame.scrollTop = cell.offsetTop - (frame.clientHeight - cell.offsetHeight) / 2;
    }
  }

  function select(index: number): void {
    currentRow()?.classList.remove("point-current");
    const moved = selected !== index;
    selected = index;
    state.focus = selected < 0 ? null : selected;
    tools.update(visible);
    if (moved && state.marks.length) state.changed();
    cells.forEach((cell, i) => {
      cell.tabIndex = i === selected ? 0 : -1;
      cell.setAttribute("aria-pressed", String(i === selected));
    });
    currentRow()?.classList.add("point-current");
    actions.hidden = selected < 0;
    if (selected < 0) {
      const reset = briefButton("显示全部采样点", "point-reset");
      reset.addEventListener("click", () => {
        showAll();
        cells[0]?.focus();
      });
      detail.replaceChildren(h("p", { text: "当前分类没有匹配的点，已标记的点仍在清单中。" }), reset);
      return;
    }
    if (frame.isConnected) reveal();
    else requestAnimationFrame(reveal);
    detail.replaceChildren(
      h("strong", { text: pointTitle(data, selected) }),
      summary(data.rows[selected]!, (other ? "A · " : "") + report.baseline_name),
      ...(other ? [summary(other.rows[selected]!, "B · " + other.report.baseline_name)] : []),
    );
  }
  function filter(indices: number[]): void {
    visible = indices;
    cells.forEach((cell, i) => { cell.disabled = !visible.includes(i); });
    select(visible.includes(selected) ? selected : visible[0] ?? -1);
  }
  const root = h("div", { className: "point-map", attrs: { id: "point-map" } }, [
    h("div", { className: "point-plot" }, [
      h("h3", { text: "采样图 · " + axes }),
      h("p", { className: "card-note", text: (other ? "每格左 A、右 B。" : "") +
        "未过表示未通过，缺项表示数据不足。淡色点在当前分类外，右上角三角标记待复核点。方向键选点，Home / End 跳到首末点。" }),
      frame,
    ]),
    h("div", { className: "point-panel" }, [detail, actions, tools.workflow, tools.editor]),
  ]);
  return { root, filter, bulk: tools.bulk, tray: tools.tray };
}
