import { h } from "./dom.ts";
import { failedShell } from "./render-shell.ts";
import { stateLine } from "./state-line.ts";
import type { TreeView } from "./tree.ts";

export function auditViewsPlaceholder(
  id: "factors" | "cases",
  title: string,
  message: string,
  kind: "pending" | "loading",
): HTMLElement {
  return h("section", {
    className: "card card-span-6 state-shell",
    attrs: { id, "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

export function recordsPlaceholder(
  id: string,
  title: string,
  message: string,
  kind: "pending" | "loading",
  span: "card-span-3" | "card-span-6",
): HTMLElement {
  return h("section", {
    className: `card ${span} state-shell`,
    attrs: { id, "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

export function replaceRecordsPlaceholder(
  current: HTMLElement,
  id: string,
  title: string,
  message: string,
  span: "card-span-3" | "card-span-6",
  replace: (current: HTMLElement, next: HTMLElement) => void,
): HTMLElement {
  const next = recordsPlaceholder(id, title, message, "loading", span);
  replace(current, next);
  return next;
}

export function replaceAuditPlaceholder(
  current: HTMLElement,
  id: "factors" | "cases",
  title: string,
  message: string,
  replace: (current: HTMLElement, next: HTMLElement) => void,
): HTMLElement {
  const next = auditViewsPlaceholder(id, title, message, "loading");
  replace(current, next);
  return next;
}

export function compareLeadPlaceholder(message: string, kind: "pending" | "loading" | "error"): HTMLElement {
  const mark = kind === "loading" ? "正在读取" : kind === "error" ? "读取失败" : "待读取";
  return h("div", {
    className: "compare-lead state-shell",
    attrs: { id: "compare", "data-state": kind, "aria-busy": kind === "loading" ? "true" : "false" },
  }, [
    h("h2", { text: "方案对照" }),
    stateLine(mark, message, kind === "pending" ? "pending" : kind),
    h("p", { className: "card-note", text: "对照表、参数差异与扫频只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

export function treeViewNeedsDetailViews(view: TreeView): boolean {
  return view === "geometry" || view === "basis" || view === "compare" || view === "records" || view === "imaging";
}

export function imagingPlaceholder(message: string, kind: "pending" | "loading" | "error", retry?: () => void): HTMLElement {
  if (kind === "error") {
    return h("div", { className: "lead-trades" }, [
      failedShell("access-region", "区域", message, "card-span-3", retry),
      failedShell("access-pass", "过境", message, "card-span-3", retry),
      failedShell("access-bus", "这趟母线", message, "card-span-3", retry),
    ]);
  }
  return h("div", {
    className: "lead-trades state-shell",
    attrs: { "data-state": kind, "aria-busy": kind === "loading" ? "true" : "false" },
  }, [
    detailPlaceholder("access-region", "区域", message, "card-span-3", kind),
    detailPlaceholder("access-pass", "过境", message, "card-span-3", kind),
    detailPlaceholder("access-bus", "这趟母线", message, "card-span-3", kind),
  ]);
}

export function detailPlaceholder(
  id: string,
  title: string,
  message: string,
  span: "card-span-3" | "card-span-6",
  kind: "pending" | "loading" = "pending",
): HTMLElement {
  return h("section", {
    className: `card ${span} state-shell`,
    attrs: { id, "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

export function accessPlaceholder(message: string, kind: "pending" | "loading"): HTMLElement {
  return h("section", {
    className: "card card-span-6 state-shell",
    attrs: { id: "access", "aria-busy": kind === "loading" ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: "成像过境" }),
    stateLine(kind === "loading" ? "正在读取" : "待读取", message, kind),
    h("p", { className: "card-note", text: "这里只呈现已经发表的夹具。浏览器不求解。" }),
  ]);
}

export function anchor(text: string, href: string): HTMLAnchorElement {
  return h("a", { text, attrs: { href, "aria-label": text } });
}
