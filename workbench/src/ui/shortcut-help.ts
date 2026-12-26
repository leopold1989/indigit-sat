import { h } from "../dom.ts";
import {
  createShortcutHelpTrigger,
  decideShortcutHelpAction,
  nextShortcutHelpOpen,
  shortcutTargetFromEvent,
} from "./shortcut-keys.ts";
import { groupedRows } from "./shortcut-help-bindings.ts";
import { keepShortcutHelpFocusInside, trapShortcutHelpTab } from "./shortcut-help-focus.ts";

export {
  SHORTCUT_HELP_TRIGGER_ID,
  createShortcutHelpTrigger,
  decideShortcutHelpAction,
  hasShortcutModifier,
  isEditableShortcutTarget,
  isHelpToggleKey,
  nextShortcutHelpOpen,
  shortcutDialogOpen,
  shortcutTargetFromEvent,
} from "./shortcut-keys.ts";
export type {
  ShortcutBinding,
  ShortcutEventLike,
  ShortcutHelpAction,
  ShortcutHelpDecisionInput,
  ShortcutTargetLike,
} from "./shortcut-keys.ts";
export { SHORTCUT_BINDINGS } from "./shortcut-help-bindings.ts";

export interface ShortcutHelp {
  trigger: HTMLButtonElement;
  isOpen: () => boolean;
  open: () => void;
  close: () => void;
}

/** 顶栏按钮与 `?` 打开只读快捷键帮助。监听在这里登记，树的 Escape 仍由 render.ts 处理。 */
export function mountShortcutHelp(existingTrigger?: HTMLButtonElement): ShortcutHelp {
  const trigger = existingTrigger ?? createShortcutHelpTrigger();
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
    trapShortcutHelpTab(event, layer, dialog, closing);
  };

  const keepFocusInside = (event: FocusEvent): void => {
    keepShortcutHelpFocusInside(event, layer, dialog, closing);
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
