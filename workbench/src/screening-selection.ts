import { parseScreening, statuses, type Screening, type View } from "./screening.ts";
import { alignScreening, availableViews, type PairView, type ScreeningPair } from "./screening-compare.ts";

export type SelectionView = View | PairView;
export type Selection =
  | { kind: "empty"; view: "all" }
  | { kind: "single"; data: Screening; view: View }
  | { kind: "pair"; data: ScreeningPair; view: PairView };

export const maxReportBytes = 2 * 1024 * 1024;

export function parseSelection(texts: string[], view: string): Selection {
  if (texts.length > 2) throw new Error("请选择一份或两份报告。");
  const [a, b] = texts.map((text, index) => {
    try {
      if (new TextEncoder().encode(text).length > maxReportBytes) throw new Error("报告超过 2 MiB，请检查文件。");
      return parseScreening(text);
    } catch (error) {
      if (texts.length === 1 || !(error instanceof Error)) throw error;
      throw new Error((index === 0 ? "报告 A · " : "报告 B · ") + error.message, { cause: error });
    }
  });
  if (a && b) {
    const data = alignScreening(a, b);
    const selected = availableViews(data).find((key) => key === view);
    if (selected) return { kind: "pair", data, view: selected };
  } else if (a && Object.hasOwn(statuses, view)) {
    return { kind: "single", data: a, view: view as View };
  } else if (!a && view === "all") {
    return { kind: "empty", view };
  }
  throw new Error("当前报告不支持此筛选分类。");
}
