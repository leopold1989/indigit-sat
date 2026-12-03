import { h } from "./dom.ts";

/** 读取过程、尚未读取、失败、前缀不一致。失败才用警告色。 */
export type ReadState = "loading" | "pending" | "error" | "stale";

export function stateLine(mark: string, message: string, kind: ReadState, statusKey?: string): HTMLElement {
  const alert = kind === "error";
  const attrs: Record<string, string> = {
    role: alert ? "alert" : "status",
    "data-state": kind,
  };
  if (statusKey !== undefined) attrs["data-shell"] = statusKey;
  return h("p", {
    className: alert ? "notice state-line" : "state-line",
    attrs,
  }, [
    h("span", { className: "state-mark", attrs: { "data-state": kind }, text: mark }),
    h("span", { className: "state-detail", text: message }),
  ]);
}

/** 视口状态句。loading 与 ready 不用警告色；error 才用。 */
export function markReadout(node: HTMLElement, kind: "loading" | "error" | "ready", text: string): void {
  node.dataset.state = kind;
  node.textContent = text;
}
