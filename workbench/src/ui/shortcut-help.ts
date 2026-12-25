import { h } from "../dom.ts";

/** 只登记页面上已经接上的按键。没有行为的组合不写进来。 */
export interface ShortcutBinding {
  keys: string;
  label: string;
  scope: string;
  group: "通用" | "视图切换" | "3D / 时间轴";
}

/**
 * 已用 rg 核对的 keydown 监听：
 * render.ts 树导航与一维扫频逐点聚焦、render-audit.ts 因素/工况与检索、
 * access-view.ts 成像播放步进、本文件的 ? / Escape。
 * 三维视口聚焦时按 R 重置默认视角，写入本表。输入框内不触发。
 */
export const SHORTCUT_BINDINGS: readonly ShortcutBinding[] = [
  { keys: "?", label: "打开或关闭快捷键帮助", scope: "焦点不在输入框、文本框、下拉框或可编辑区域里，且未按 Ctrl / Meta / Alt", group: "通用" },
  { keys: "Escape", label: "关闭快捷键帮助，并把焦点归还顶栏按钮", scope: "帮助面板打开时", group: "通用" },
  { keys: "Escape", label: "返回上一层", scope: "不在根层，且焦点不在输入框里", group: "视图切换" },
  { keys: "Escape", label: "清空「只改一项」检索词", scope: "焦点在 #factors 的关键词输入框里，且检索词不是空的", group: "视图切换" },
  { keys: "Enter", label: "聚焦第一条命中的只改一项", scope: "焦点在 #factors 的关键词输入框里，且当前筛选有命中", group: "视图切换" },
  { keys: "Enter", label: "打开焦点所在的树节点", scope: "路径、根卡，以及带「打开」的卡片", group: "视图切换" },
  { keys: "Space", label: "打开焦点所在的树节点", scope: "路径、根卡，以及带「打开」的卡片", group: "视图切换" },
  { keys: "← → ↑ ↓", label: "在当前这一组标签里切换", scope: "焦点在「只改一项」或「命名工况」里", group: "视图切换" },
  { keys: "Home", label: "切到这一组的第一项", scope: "焦点在「只改一项」或「命名工况」里", group: "视图切换" },
  { keys: "End", label: "切到这一组的最后一项", scope: "焦点在「只改一项」或「命名工况」里", group: "视图切换" },
  { keys: "← →", label: "切换一维扫频已发表工况点", scope: "焦点在 #compare 的扫频趋势图或扫频表行上", group: "视图切换" },
  { keys: "Home", label: "选中一维扫频第一个已发表工况点", scope: "焦点在 #compare 的扫频趋势图或扫频表行上", group: "视图切换" },
  { keys: "End", label: "选中一维扫频最后一个已发表工况点", scope: "焦点在 #compare 的扫频趋势图或扫频表行上", group: "视图切换" },
  { keys: "Escape", label: "清除一维扫频选中工况点", scope: "焦点在 #compare 的参数扫频预览里，且已有选中点", group: "视图切换" },
  { keys: "Space", label: "播放或暂停成像过境", scope: "焦点在 #access 的播放控制或视口里，且不在按钮或输入框上", group: "3D / 时间轴" },
  { keys: "← →", label: "按已发表样本前后各走一步", scope: "焦点在 #access 的播放控制或视口里", group: "3D / 时间轴" },
  { keys: "R", label: "重置默认视角", scope: "焦点在方案几何或成像过境的三维视口容器里，且不在输入框、文本框或快捷键帮助打开时", group: "3D / 时间轴" },
];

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

export interface ShortcutHelp {
  trigger: HTMLButtonElement;
  isOpen: () => boolean;
  open: () => void;
  close: () => void;
}

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

function focusablesIn(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(
    (el) => !el.hidden && el.getClientRects().length > 0,
  );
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

function groupedRows(): HTMLElement[] {
  const groups: Array<ShortcutBinding["group"]> = ["通用", "视图切换", "3D / 时间轴"];
  return groups.map((group) => {
    const items = SHORTCUT_BINDINGS.filter((binding) => binding.group === group).map((binding) =>
      h("li", { className: "shortcut-row" }, [
        h("span", { className: "shortcut-keys", text: binding.keys }),
        h("span", { className: "shortcut-label", text: binding.label }),
        h("span", { className: "shortcut-scope", text: binding.scope }),
      ]),
    );
    return h("section", { className: "shortcut-group" }, [
      h("h3", { className: "shortcut-group-title", text: group }),
      h("ul", { className: "shortcut-list" }, items),
    ]);
  });
}

/** 顶栏按钮与 `?` 打开只读快捷键帮助。监听在这里登记，树的 Escape 仍由 render.ts 处理。 */
export function mountShortcutHelp(): ShortcutHelp {
  const trigger = h("button", {
    className: "ghost shortcut-help-trigger",
    text: "快捷键",
    attrs: {
      type: "button",
      id: "shortcut-help-trigger",
      "aria-haspopup": "dialog",
      "aria-expanded": "false",
      "aria-controls": "shortcut-help-dialog",
      "aria-label": "打开快捷键帮助",
    },
  });
  const closeButton = h("button", {
    className: "ghost shortcut-help-close",
    text: "关闭",
    attrs: { type: "button", "aria-label": "关闭快捷键帮助" },
  });
  const dialog = h("div", {
    className: "shortcut-dialog",
    attrs: {
      id: "shortcut-help-dialog",
      role: "dialog",
      "aria-modal": "true",
      "aria-labelledby": "shortcut-title",
    },
  }, [
    h("div", { className: "shortcut-dialog-head" }, [
      h("h2", { text: "快捷键", attrs: { id: "shortcut-title" } }),
      closeButton,
    ]),
    h("p", { className: "card-note", text: "只列出已经接上的按键。没有写在这里的按键不会额外做事。" }),
    ...groupedRows(),
  ]);
  const layer = h("div", { className: "shortcut-layer", attrs: { hidden: "hidden" } }, [
    h("div", { className: "shortcut-backdrop" }),
    dialog,
  ]);
  let closeToken = 0;
  let closeTimer = 0;
  let closing = false;
  let closeOnEnd: ((event: TransitionEvent) => void) | null = null;

  const setExpanded = (open: boolean): void => {
    trigger.setAttribute("aria-expanded", open ? "true" : "false");
    trigger.setAttribute("aria-label", open ? "关闭快捷键帮助" : "打开快捷键帮助");
  };

  const restoreTriggerFocus = (): void => {
    if (document.body.contains(trigger)) trigger.focus();
  };

  const trapTab = (event: KeyboardEvent): void => {
    if (layer.hidden || closing || event.key !== "Tab") return;
    const items = focusablesIn(dialog);
    if (items.length === 0) {
      event.preventDefault();
      return;
    }
    const first = items[0]!;
    const last = items[items.length - 1]!;
    const active = document.activeElement;
    const inside = active instanceof HTMLElement && dialog.contains(active);
    if (event.shiftKey) {
      if (!inside || active === first) {
        event.preventDefault();
        last.focus();
      }
      return;
    }
    if (!inside || active === last) {
      event.preventDefault();
      first.focus();
    }
  };

  const keepFocusInside = (event: FocusEvent): void => {
    if (layer.hidden || closing) return;
    if (event.target instanceof HTMLElement && dialog.contains(event.target)) return;
    const items = focusablesIn(dialog);
    items[0]?.focus();
  };

  const clearCloseWait = (): void => {
    if (closeTimer !== 0) {
      window.clearTimeout(closeTimer);
      closeTimer = 0;
    }
    if (closeOnEnd !== null) {
      dialog.removeEventListener("transitionend", closeOnEnd);
      closeOnEnd = null;
    }
  };
  const finishClose = (token: number): void => {
    if (token !== closeToken) return;
    closeToken += 1;
    closing = false;
    clearCloseWait();
    layer.hidden = true;
    delete layer.dataset.open;
    setExpanded(false);
    restoreTriggerFocus();
  };
  const close = (): void => {
    if (layer.hidden) return;
    if (closing) {
      finishClose(closeToken);
      return;
    }
    if (layer.dataset.open !== "true") return;
    const token = ++closeToken;
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduce) {
      finishClose(token);
      return;
    }
    closing = true;
    delete layer.dataset.open;
    const onEnd = (event: TransitionEvent): void => {
      if (event.target !== dialog) return;
      finishClose(token);
    };
    closeOnEnd = onEnd;
    dialog.addEventListener("transitionend", onEnd);
    closeTimer = window.setTimeout(() => {
      finishClose(token);
    }, 180);
  };
  const open = (): void => {
    if (!closing && layer.dataset.open === "true") {
      close();
      return;
    }
    closeToken += 1;
    closing = false;
    clearCloseWait();
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduce) {
      layer.dataset.open = "true";
      layer.hidden = false;
    } else {
      layer.hidden = false;
      void layer.offsetWidth;
      layer.dataset.open = "true";
    }
    setExpanded(true);
    closeButton.focus();
  };

  trigger.addEventListener("click", () => {
    if (layer.hidden || closing) open();
    else close();
  });
  closeButton.addEventListener("click", () => {
    close();
  });
  layer.addEventListener("click", (event) => {
    if (event.target === layer || (event.target instanceof Element && event.target.classList.contains("shortcut-backdrop"))) {
      close();
    }
  });
  dialog.addEventListener("keydown", trapTab);
  layer.addEventListener("focusin", keepFocusInside);
  document.addEventListener("keydown", (event) => {
    const action = decideShortcutHelpAction({
      event: {
        key: event.key,
        code: event.code,
        shiftKey: event.shiftKey,
        ctrlKey: event.ctrlKey,
        metaKey: event.metaKey,
        altKey: event.altKey,
      },
      target: shortcutTargetFromEvent(event),
      dialogOpen: layer.hidden === false,
    });
    if (action === "ignore") return;
    if (action === "escape") {
      event.preventDefault();
      event.stopPropagation();
      close();
      return;
    }
    if (action === "toggle") {
      event.preventDefault();
      if (nextShortcutHelpOpen(layer.hidden === false, "toggle")) open();
      else close();
    }
  }, true);

  document.body.append(layer);
  return {
    trigger,
    isOpen: () => layer.hidden === false,
    open,
    close,
  };
}
