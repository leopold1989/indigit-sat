import { h } from "../dom.ts";

/** 只登记页面上已经接上的按键。没有行为的组合不写进来。 */
export interface ShortcutBinding {
  keys: string;
  label: string;
  scope: string;
  group: "通用" | "视图切换" | "3D / 时间轴";
}

export interface ShortcutEventLike {
  key: string;
  code?: string;
  shiftKey?: boolean;
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
}

export interface ShortcutTargetLike {
  tagName?: string;
  isContentEditable?: boolean;
}

export type ShortcutHelpAction = "toggle" | "open" | "close" | "escape" | "ignore";

export interface ShortcutHelpDecisionInput {
  event: ShortcutEventLike;
  target: ShortcutTargetLike | null;
  dialogOpen: boolean;
}

/** 输入框、文本框、下拉框或 contenteditable 内部不抢 `?`。 */
export function isEditableShortcutTarget(target: ShortcutTargetLike | null): boolean {
  if (target === null) return false;
  const tag = (target.tagName ?? "").toLowerCase();
  if (tag === "input" || tag === "textarea" || tag === "select") return true;
  return target.isContentEditable === true;
}

export function hasShortcutModifier(event: ShortcutEventLike): boolean {
  return event.ctrlKey === true || event.metaKey === true || event.altKey === true;
}

/** `?` 与 `Shift+/` 视为同一帮助开关键。 */
export function isHelpToggleKey(event: ShortcutEventLike): boolean {
  if (event.key === "?") return true;
  return event.code === "Slash" && event.shiftKey === true;
}

export function decideShortcutHelpAction(input: ShortcutHelpDecisionInput): ShortcutHelpAction {
  const { event, target, dialogOpen } = input;
  if (event.key === "Escape") return dialogOpen ? "escape" : "ignore";
  if (hasShortcutModifier(event)) return "ignore";
  if (!isHelpToggleKey(event)) return "ignore";
  if (isEditableShortcutTarget(target)) return "ignore";
  return "toggle";
}

export function nextShortcutHelpOpen(currentlyOpen: boolean, action: ShortcutHelpAction): boolean {
  if (action === "toggle") return !currentlyOpen;
  if (action === "open") return true;
  if (action === "close" || action === "escape") return false;
  return currentlyOpen;
}

export function shortcutTargetFromEvent(event: KeyboardEvent): ShortcutTargetLike | null {
  const node = event.target;
  if (!(node instanceof HTMLElement)) return null;
  const editable = node.closest("[contenteditable=''], [contenteditable='true']");
  return {
    tagName: node.tagName,
    isContentEditable: node.isContentEditable || editable !== null,
  };
}

export function shortcutDialogOpen(): boolean {
  if (typeof document === "undefined") return false;
  const layer = document.querySelector(".shortcut-layer");
  return layer instanceof HTMLElement && layer.hidden === false;
}

export const SHORTCUT_HELP_TRIGGER_ID = "shortcut-help-trigger";

/** 顶栏快捷键入口。帮助表本身按需载入，不进入首屏预加载。 */
export function createShortcutHelpTrigger(): HTMLButtonElement {
  return h("button", {
    className: "ghost shortcut-help-trigger",
    text: "快捷键",
    attrs: {
      type: "button",
      id: SHORTCUT_HELP_TRIGGER_ID,
      "aria-haspopup": "dialog",
      "aria-expanded": "false",
      "aria-controls": "shortcut-help-dialog",
      "aria-label": "打开快捷键帮助",
    },
  });
}
