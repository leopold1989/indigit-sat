import { h } from "./dom.ts";
import type { WorkbenchNodes } from "./render-nodes.ts";
import { isTreeView, treeCrumbs, treeHash, treeParent, treeViewFromHash, type TreeView } from "./tree.ts";
import type { ShortcutHelp } from "./ui/shortcut-help.ts";

export function treeCard(view: TreeView, title: string, note: string): HTMLButtonElement {
  return h("button", {
    className: "card tree-card card-span-3",
    attrs: { type: "button", "data-tree-open": view, "aria-label": `打开 ${title}` },
  }, [
    h("span", { className: "tree-kicker", text: "打开" }),
    h("span", { className: "tree-title", text: title }),
    h("span", { className: "tree-note", text: note }),
  ]);
}

function widen(node: HTMLElement): HTMLElement {
  node.classList.remove("card-span-3");
  node.classList.add("card-span-6");
  return node;
}

export interface TreeStage {
  views: Record<TreeView, HTMLElement[]>;
  pool: HTMLElement;
  stage: HTMLElement;
  path: HTMLElement;
  hint: HTMLElement;
}

export function createTreeStage(nodes: WorkbenchNodes): TreeStage {
  const launchDoor = widen(treeCard(
    "launch",
    "发射约束",
    "已发表的质量、包络和入轨假定，以及 Go 写出的一致性结论。浏览器不求解运载。",
  ));
  const coverageDoor = widen(treeCard(
    "coverage",
    "覆盖与重访",
    "同一假定区域上已经发表的几何覆盖。重访间隔没有发表时保持缺失。浏览器不求解覆盖，不重算重访。",
  ));
  const networkDoor = widen(treeCard(
    "conductance-network",
    "导热网络",
    "已发表的线性导热。节点只是帆板、本体和散热面。浏览器不解这个网络。",
  ));
  const islDoor = widen(treeCard(
    "isl",
    "星间视线",
    "两份设计轨道在假定轨道正午的距离和地球遮挡。浏览器不求解视线。",
  ));
  const validationDoor = widen(treeCard(
    "validation",
    "验证清单",
    "已发表方案量的台账。参考测量、误差和不确定度保持缺失。浏览器不计算误差。",
  ));
  const recordsDoor = widen(treeCard(
    "records",
    "账本与记录",
    "瓦特账本、地影参考、不变的量、适用域和命令行原文。浏览器不重算。",
  ));
  const rootCards = [
    treeCard("imaging", "区域成像", "已发表的一次访问。打开后是区域、过境和这趟母线。过境可以再进五拍播放。"),
    treeCard("compare", "方案对照", "功率裕度、地影能量和温度包络。只改一项和工况在同一层。轨道高度和升交点地方时 LTAN 仍是方案输入。"),
    treeCard("basis", "依据", "来源与证据。核对完成前科学状态是未验证。"),
    treeCard("geometry", "方案几何", "两个方案的 glTF 视口。几何权威仍是带单位的参数化方案。"),
  ];
  const views: Record<TreeView, HTMLElement[]> = {
    root: rootCards,
    imaging: [nodes.imagingTrades, coverageDoor],
    playback: [nodes.accessNode],
    compare: [nodes.compareLeadNode, nodes.factorsNode, nodes.casesNode, nodes.schemes, launchDoor, islDoor, networkDoor, recordsDoor],
    launch: [nodes.launchNode],
    coverage: [nodes.coverageNode],
    "conductance-network": [nodes.networkNode],
    isl: [nodes.islNode],
    validation: [nodes.validationNode],
    records: [nodes.ledgerNode, nodes.referenceNode, nodes.unchangedNode, nodes.domainsNode, nodes.refinementNode, nodes.otherValueNode, nodes.auxiliaryNode, nodes.notesCard, nodes.modelCard, nodes.workspace],
    basis: [nodes.provenanceSection, nodes.evidenceSection, validationDoor],
    geometry: [nodes.geometry],
  };
  return {
    views,
    pool: h("div", { attrs: { id: "tree-pool", hidden: "hidden" } }),
    stage: h("div", { className: "tree-stage", attrs: { id: "tree-stage", tabindex: "-1" } }),
    path: h("nav", { className: "tree-path", attrs: { "aria-label": "路径" } }),
    hint: h("p", { className: "tree-hint", text: "回车或空格打开下一层。Escape 返回上一层。按 ? 打开快捷键帮助。" }),
  };
}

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
