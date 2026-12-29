import { isRecord } from "./json.ts";
import { visibleRows } from "./screening.ts";
import type { Selection } from "./screening-selection.ts";

export const maxPointNote = 240;
export const reviewStates = { pending: "待复核", needs_data: "待补数据", reviewed: "已复核" } as const;
export type ReviewState = keyof typeof reviewStates;
export const reviewKeys = Object.keys(reviewStates) as ReviewState[];

export interface PointMark {
  index: number;
  note: string;
  progress?: ReviewState;
}

export interface PointReview {
  marks: PointMark[];
  focus: number | null;
}

export interface PointSession extends PointReview {
  filter: ReviewState | "all";
  query: string;
  changed: () => void;
}

export function emptyPoints(): PointReview {
  return { marks: [], focus: null };
}

/** 仅当前焦点受分类约束。清单可含其他分类，索引必须按已核对的原始序号递增。 */
export function readPoints(raw: unknown, selection: Selection, withProgress = false): PointReview {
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
    const mark: PointMark = { index: item.index, note: item.note };
    if (withProgress) {
      const progress = reviewKeys.find((key) => key === item.progress);
      if (!progress) throw new Error("采样点处理状态无效。");
      mark.progress = progress;
    } else if (Object.hasOwn(item, "progress")) {
      throw new Error("旧版清单不能携带处理状态。");
    }
    return mark;
  });
  return { marks, focus };
}

export function newMarks(existing: PointMark[], visible: number[]): PointMark[] {
  const seen = new Set(existing.map((mark) => mark.index));
  const result: PointMark[] = [];
  for (const index of visible) {
    if (seen.has(index)) continue;
    result.push({ index, note: "" });
    seen.add(index);
  }
  return result;
}

/** 只撤回该批中未编辑的原条目，保留手动重新加入的同序号条目。 */
export function undoMarks(marks: PointMark[], batch: Set<PointMark>): PointMark[] {
  return marks.filter((m) => !batch.has(m) || m.note !== "" || (m.progress ?? "pending") !== "pending");
}

export function nextTodo(marks: PointMark[], focus: number | null): PointMark | undefined {
  const remaining = marks.filter((m) => m.index !== focus && m.progress !== "reviewed");
  return remaining.find((m) => focus === null || m.index > focus) ?? remaining[0];
}
