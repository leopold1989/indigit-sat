import { h } from "./dom.ts";
import { isTreeView, treeCrumbs, treeHash, treeParent, treeViewFromHash, type TreeView } from "./tree.ts";
import type { ShortcutHelp } from "./ui/shortcut-help.ts";

export interface TreeController {
  currentView: () => TreeView | null;
  showTree: (view: TreeView, animateEnter: boolean) => void;
  goTree: (view: TreeView) => void;
  applyTree: (hash: string, animate: boolean) => void;
  bindTreeInput: () => void;
}

export function createTreeController(options: {
  views: Record<TreeView, HTMLElement[]>;
  pool: HTMLElement;
  stage: HTMLElement;
  path: HTMLElement;
  treeViewListeners: Array<(view: TreeView) => void>;
  syncExport: (hash: string) => void;
  openFold: (hash: string) => void;
  ensureBranch: () => Promise<unknown>;
  ensureAccessViews: () => Promise<void>;
  shortcuts: () => ShortcutHelp;
}): TreeController {
  const {
    views,
    pool,
    stage,
    path,
    treeViewListeners,
    syncExport,
    openFold,
    ensureBranch,
    ensureAccessViews,
    shortcuts,
  } = options;
  let currentView: TreeView | null = null;
  let leaveTimer = 0;

  const crumbButtons = (view: TreeView): HTMLElement[] => {
    const crumbs = treeCrumbs(view);
    const nodesOut: HTMLElement[] = [];
    crumbs.forEach((crumb, index) => {
      if (index > 0) nodesOut.push(h("span", { className: "tree-sep", text: "/", attrs: { "aria-hidden": "true" } }));
      const current = index === crumbs.length - 1;
      nodesOut.push(h("button", {
        className: current ? undefined : "ghost",
        text: crumb.label,
        attrs: {
          type: "button",
          "data-tree-open": crumb.view,
          "aria-label": current ? `当前位置 ${crumb.label}` : `打开 ${crumb.label}`,
          ...(current ? { "aria-current": "true" } : {}),
        },
      }));
    });
    return nodesOut;
  };

  const placeTree = (view: TreeView): void => {
    for (const node of [...stage.children]) pool.append(node);
    for (const node of views[view]) stage.append(node);
    currentView = view;
    path.replaceChildren(...crumbButtons(view));
    for (const listener of treeViewListeners) listener(view);
  };

  const showTree = (view: TreeView, animateEnter: boolean): void => {
    const changed = view !== currentView;
    placeTree(view);
    stage.classList.remove("tree-leave");
    if (view !== "root") void ensureBranch();
    if (view === "playback") void ensureAccessViews();
    if (!changed || !animateEnter || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      stage.classList.remove("tree-enter");
      return;
    }
    stage.classList.remove("tree-enter");
    void stage.offsetWidth;
    stage.classList.add("tree-enter");
    const current = path.querySelector("[aria-current='true']");
    if (current instanceof HTMLElement) {
      const headerEl = document.querySelector("header.top");
      const headerBottom = headerEl instanceof HTMLElement ? headerEl.getBoundingClientRect().bottom : 0;
      current.style.scrollMarginTop = `${Math.ceil(headerBottom + 8)}px`;
      current.focus();
    }
  };

  const goTree = (view: TreeView): void => {
    const commit = (): void => {
      const hash = treeHash(view);
      if (hash === "") {
        if (location.hash !== "" && location.hash !== "#") {
          history.pushState(null, "", `${location.pathname}${location.search}`);
        }
        showTree("root", true);
        syncExport("");
        openFold("");
        return;
      }
      if (location.hash === hash) {
        showTree(view, true);
        syncExport(hash);
        openFold(hash);
        return;
      }
      location.hash = hash;
    };
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduce || currentView === null || currentView === view) {
      commit();
      return;
    }
    stage.classList.remove("tree-enter");
    stage.classList.add("tree-leave");
    window.clearTimeout(leaveTimer);
    leaveTimer = window.setTimeout(() => {
      stage.classList.remove("tree-leave");
      commit();
    }, 120);
  };

  const applyTree = (hash: string, animate: boolean): void => {
    window.clearTimeout(leaveTimer);
    stage.classList.remove("tree-leave");
    showTree(treeViewFromHash(hash), animate);
  };

  const bindTreeInput = (): void => {
    document.addEventListener("keydown", (event) => {
      if (event.key === "Escape") {
        if (shortcuts().isOpen()) {
          event.preventDefault();
          shortcuts().close();
          return;
        }
        if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLSelectElement) return;
        if (event.defaultPrevented) return;
        if (currentView === null || currentView === "root") return;
        event.preventDefault();
        goTree(treeParent(currentView));
        return;
      }
      const openKey = event.key === "Enter" || event.key === " ";
      if (!openKey) return;
      const opener = event.target instanceof Element ? event.target.closest("[data-tree-open]") : null;
      if (!(opener instanceof HTMLElement)) return;
      const next = opener.dataset.treeOpen;
      if (!isTreeView(next)) return;
      event.preventDefault();
      goTree(next);
    });
    document.addEventListener("click", (event) => {
      const opener = event.target instanceof Element ? event.target.closest("[data-tree-open]") : null;
      if (!(opener instanceof HTMLElement)) return;
      const next = opener.dataset.treeOpen;
      if (!isTreeView(next)) return;
      event.preventDefault();
      goTree(next);
    });
  };

  return {
    currentView: () => currentView,
    showTree,
    goTree,
    applyTree,
    bindTreeInput,
  };
}