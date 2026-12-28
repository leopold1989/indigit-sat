import { isRecord } from "./json.ts";
import { visibleRows } from "./screening.ts";
import type { Selection } from "./screening-selection.ts";

export const maxPointNote = 240;

export interface PointMark {
  index: number;
  note: string;
}

export interface PointReview {
  marks: PointMark[];
  focus: number | null;
}

export interface PointSession extends PointReview {
  changed: () => void;
}

export function emptyPoints(): PointReview {
  return { marks: [], focus: null };
}

/** 仅当前焦点受分类约束。清单可含其他分类，索引必须按已核对的原始序号递增。 */
export function readPoints(raw: unknown, selection: Selection): PointReview {
  if (selection.kind === "empty" || !isRecord(raw) || !Array.isArray(raw.marks) || !raw.marks.length) {
    throw new Error("待复核清单或对应报告缺失。");
  }
  const total = selection.kind === "pair" ? selection.data.groups.all.length : selection.data.rows.length;
  if (raw.marks.length > total) throw new Error("待复核清单超出报告点数。");
  const visible = selection.kind === "pair"
    ? selection.data.groups[selection.view].map((r) => r.a.point.index)
    : visibleRows(selection.data, selection.view).map((r) => r.point.index);
  const focus = raw.focus;
  if ((focus !== null && (typeof focus !== "number" || !visible.includes(focus))) ||
      (focus === null && visible.length > 0)) {
    throw new Error("采样图选中点与筛选分类不符。");
  }
  let previous = -1;
  const marks = raw.marks.map((item: unknown) => {
    if (!isRecord(item) || typeof item.index !== "number" || !Number.isInteger(item.index) ||
        item.index <= previous || item.index >= total) throw new Error("待复核序号重复、乱序或越界。");
    if (typeof item.note !== "string" || item.note.length > maxPointNote) throw new Error("采样点备注无效或过长。");
    previous = item.index;
    return { index: item.index, note: item.note };
  });
  return { marks, focus };
}
