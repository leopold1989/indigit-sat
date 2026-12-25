/**
 * `#compare` 懒加载块内的复制反馈。
 * 异步写剪贴板、回显状态，并在短时后复位。不引入额外依赖。
 */

import { applyCopyStatus, copyText } from "../clipboard.ts";

export const COMPARE_COPY_RESET_MS = 2400;

export interface CompareCopyFeedbackOptions {
  okText?: string | (() => string);
  resetMs?: number;
  beforeStatus?: () => void;
  stopPropagation?: boolean;
}

const resetTimers = new WeakMap<HTMLElement, number>();

export function bindCompareCopyFeedback(
  button: HTMLElement,
  status: HTMLElement,
  readText: () => string,
  options: CompareCopyFeedbackOptions = {},
): void {
  const resetMs = options.resetMs ?? COMPARE_COPY_RESET_MS;
  button.addEventListener("click", (event) => {
    if (options.stopPropagation === true) event.stopPropagation();
    const okText = typeof options.okText === "function" ? options.okText() : (options.okText ?? "已复制");
    void copyText(readText()).then((result) => {
      options.beforeStatus?.();
      applyCopyStatus(status, result, okText);
      scheduleCopyStatusReset(status, resetMs);
    });
  });
}

export function scheduleCopyStatusReset(status: HTMLElement, resetMs = COMPARE_COPY_RESET_MS): void {
  const previous = resetTimers.get(status);
  if (previous !== undefined && typeof window !== "undefined") {
    window.clearTimeout(previous);
  }
  if (typeof window === "undefined" || resetMs <= 0) return;
  const timer = window.setTimeout(() => {
    status.textContent = "";
    status.classList.remove("mark-gap");
    resetTimers.delete(status);
  }, resetMs);
  resetTimers.set(status, timer);
}
