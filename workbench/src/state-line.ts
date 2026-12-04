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

/**
 * 字节进度。只有已知总长度、并且已经收到过未完成的一块时才插入确定进度条。
 * 一次到齐的响应不画满条。读取结束时调用 remove。
 */
export function byteMeter(host: HTMLElement, label: string): {
  report: (loaded: number, total: number) => void;
  remove: () => void;
} {
  let meter: HTMLProgressElement | undefined;
  return {
    report(loaded, total) {
      if (!Number.isFinite(loaded) || !Number.isFinite(total) || total <= 0) return;
      if (loaded >= total && meter === undefined) return;
      if (meter === undefined) {
        meter = h("progress", {
          className: "byte-progress",
          attrs: { max: String(total), value: "0", "aria-label": label },
        });
        host.insertAdjacentElement("afterend", meter);
      }
      meter.max = total;
      meter.value = Math.min(Math.max(0, loaded), total);
    },
    remove() {
      meter?.remove();
      meter = undefined;
    },
  };
}
