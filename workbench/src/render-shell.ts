import { h } from "./dom.ts";
import { stateLine } from "./state-line.ts";

export function deferredShell(id: string, title: string, message: string, statusKey: string): HTMLElement {
  const loading = message.startsWith("正在读取");
  const kind = loading ? "loading" : "pending";
  return h("section", {
    className: "card card-span-3 state-shell",
    attrs: { id, "aria-busy": loading ? "true" : "false", "data-state": kind },
  }, [
    h("h2", { text: title }),
    stateLine(loading ? "正在读取" : "待读取", message, kind, statusKey),
  ]);
}

export function setShellStatus(section: HTMLElement, statusKey: string, message: string): void {
  section.setAttribute("aria-busy", "true");
  section.dataset.state = "loading";
  const status = section.querySelector(`[data-shell="${statusKey}"]`);
  if (!(status instanceof HTMLElement)) return;
  status.dataset.state = "loading";
  status.classList.remove("notice");
  const mark = status.querySelector(".state-mark");
  const detail = status.querySelector(".state-detail");
  if (mark instanceof HTMLElement) {
    mark.dataset.state = "loading";
    mark.textContent = "正在读取";
  }
  if (detail instanceof HTMLElement) detail.textContent = message;
  else status.textContent = message;
}

export function failedShell(id: string, title: string, message: string, span: string, retry?: () => void): HTMLElement {
  const children: HTMLElement[] = [
    h("h2", { text: title }),
    stateLine("读取失败", message, "error"),
    h("p", { className: "card-note", text: "这里不编造数字，也不写出替代内容。" }),
  ];
  if (retry !== undefined) {
    children.push(h("button", {
      className: "ghost",
      text: "重试",
      attrs: { type: "button", "aria-label": `重试读取${title}` },
    }));
  }
  const section = h("section", {
    className: `card ${span} state-shell`,
    attrs: { id, "data-state": "error" },
  }, children);
  if (retry !== undefined) {
    const button = section.querySelector("button");
    if (button instanceof HTMLButtonElement) {
      button.addEventListener("click", () => {
        retry();
      });
    }
  }
  return section;
}
