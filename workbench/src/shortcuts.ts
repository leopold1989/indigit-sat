import { h } from "./dom.ts";

/** 只登记页面上已经接上的按键。没有行为的组合不写进来。 */
export interface ShortcutBinding {
  keys: string;
  label: string;
  scope: string;
}

export const SHORTCUT_BINDINGS: readonly ShortcutBinding[] = [
  { keys: "Enter", label: "打开焦点所在的树节点", scope: "路径、根卡，以及带「打开」的卡片" },
  { keys: "Space", label: "打开焦点所在的树节点", scope: "路径、根卡，以及带「打开」的卡片" },
  { keys: "Escape", label: "返回上一层。快捷键表开着时先关闭表", scope: "不在根层，且焦点不在输入框里" },
  { keys: "Escape", label: "清空「只改一项」检索词", scope: "焦点在 #factors 的关键词输入框里，且检索词不是空的" },
  { keys: "← → ↑ ↓", label: "在当前这一组标签里切换", scope: "焦点在「只改一项」或「命名工况」里" },
  { keys: "Home", label: "切到这一组的第一项", scope: "焦点在「只改一项」或「命名工况」里" },
  { keys: "End", label: "切到这一组的最后一项", scope: "焦点在「只改一项」或「命名工况」里" },
  { keys: "Space", label: "播放或暂停成像过境", scope: "焦点在 #access 的播放控制或视口里，且不在按钮或输入框上" },
  { keys: "← →", label: "按已发表样本前后各走一步", scope: "焦点在 #access 的播放控制或视口里" },
  { keys: "Shift + /", label: "打开或关闭这个快捷键表", scope: "表已经打开时，搜索框里的这一键也会关闭它" },
];

export interface ShortcutMap {
  isOpen: () => boolean;
  close: () => void;
}

const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

function focusablesIn(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(
    (el) => !el.hidden && el.getClientRects().length > 0,
  );
}

/** Shift+/ 打开可搜索的快捷键表。监听在这里登记，和树的 Escape 分开。 */
export function mountShortcutMap(): ShortcutMap {
  const rows = SHORTCUT_BINDINGS.map((binding) => {
    const item = h("li", { className: "shortcut-row" }, [
      h("span", { className: "shortcut-keys", text: binding.keys }),
      h("span", { className: "shortcut-label", text: binding.label }),
      h("span", { className: "shortcut-scope", text: binding.scope }),
    ]);
    item.dataset.search = `${binding.keys} ${binding.label} ${binding.scope}`.toLowerCase();
    return item;
  });
  const empty = h("p", { className: "card-note", text: "没有匹配的快捷键。", attrs: { hidden: "hidden" } });
  const list = h("ul", { className: "shortcut-list" }, rows);
  const search = h("input", {
    attrs: {
      type: "search",
      placeholder: "搜索快捷键",
      "aria-label": "搜索快捷键",
    },
  });
  const dialog = h("div", {
    className: "shortcut-dialog",
    attrs: { role: "dialog", "aria-modal": "true", "aria-labelledby": "shortcut-title" },
  }, [
    h("h2", { text: "快捷键", attrs: { id: "shortcut-title" } }),
    h("p", { className: "card-note", text: "只列出已经接上的按键。没有写在这里的按键不会额外做事。" }),
    search,
    list,
    empty,
  ]);
  const layer = h("div", { className: "shortcut-layer", attrs: { hidden: "hidden" } }, [
    h("div", { className: "shortcut-backdrop" }),
    dialog,
  ]);
  let returnFocus: HTMLElement | null = null;
  let closeToken = 0;
  let closeTimer = 0;
  let closing = false;
  let closeOnEnd: ((event: TransitionEvent) => void) | null = null;

  const applyFilter = (): void => {
    const query = search.value.trim().toLowerCase();
    let shown = 0;
    for (const item of rows) {
      const hit = query.length === 0 || (item.dataset.search ?? "").includes(query);
      item.hidden = !hit;
      if (hit) shown += 1;
    }
    empty.hidden = shown > 0;
    list.hidden = shown === 0;
  };
  search.addEventListener("input", applyFilter);

  const restoreOpenerFocus = (): void => {
    const target = returnFocus;
    returnFocus = null;
    if (target && document.body.contains(target)) target.focus();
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
    search.value = "";
    applyFilter();
    restoreOpenerFocus();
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
    if (returnFocus === null) {
      returnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    }
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduce) {
      layer.dataset.open = "true";
      layer.hidden = false;
    } else {
      layer.hidden = false;
      void layer.offsetWidth;
      layer.dataset.open = "true";
    }
    search.focus();
  };

  layer.addEventListener("click", (event) => {
    if (event.target === layer || (event.target instanceof Element && event.target.classList.contains("shortcut-backdrop"))) {
      close();
    }
  });
  dialog.addEventListener("keydown", trapTab);
  layer.addEventListener("focusin", keepFocusInside);
  document.addEventListener("keydown", (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    const slash = event.code === "Slash" && event.shiftKey;
    if (!slash && event.key !== "?") return;
    const typing = event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement;
    if (typing && (layer.hidden || event.target !== search)) return;
    event.preventDefault();
    open();
  });

  document.body.append(layer);
  return {
    isOpen: () => layer.hidden === false,
    close,
  };
}
