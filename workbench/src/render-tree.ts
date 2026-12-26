import { h } from "./dom.ts";
import type { WorkbenchNodes } from "./render-nodes.ts";
import { createTreeController, type TreeController } from "./render-tree-controller.ts";
import type { TreeView } from "./tree.ts";

export { createTreeController, type TreeController };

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