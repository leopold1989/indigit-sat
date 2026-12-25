import { h } from "./dom.ts";
import type { GltfMount } from "./gltf-mount.ts";
import type { AccessDocument } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import {
  accessPlaceholder,
  auditViewsPlaceholder,
  compareLeadPlaceholder,
  detailPlaceholder,
  imagingPlaceholder,
  recordsPlaceholder,
} from "./render-placeholders.ts";
import { deferredShell } from "./render-shell.ts";
import {
  ACCESS_VIEWS_PENDING_TEXT,
  COMPARE_LEAD_PENDING_TEXT,
  DETAIL_VIEWS_PENDING_TEXT,
} from "./render-texts.ts";
import type { ProvenanceItem } from "./types.ts";

export interface WorkbenchNodes {
  schemes: HTMLElement;
  caseNav: HTMLElement | undefined;
  factorNav: HTMLElement | undefined;
  workspace: HTMLElement;
  modelCard: HTMLElement;
  geometry: HTMLElement;
  evidenceSection: HTMLElement;
  provenanceSection: HTMLElement;
  geometryExportHost: HTMLElement;
  provenanceExportHost: HTMLElement;
  gltfMounts: GltfMount[];
  provenanceExportItems: ProvenanceItem[];
  accessNode: HTMLElement;
  accessPlayback: { mount: AccessMount; doc: AccessDocument } | null;
  referenceNode: HTMLElement;
  factorsNode: HTMLElement;
  casesNode: HTMLElement;
  ledgerNode: HTMLElement;
  unchangedNode: HTMLElement;
  domainsNode: HTMLElement;
  refinementNode: HTMLElement;
  otherValueNode: HTMLElement;
  auxiliaryNode: HTMLElement;
  notesCard: HTMLElement;
  imagingTrades: HTMLElement;
  compareLeadNode: HTMLElement;
  launchNode: HTMLElement;
  coverageNode: HTMLElement;
  networkNode: HTMLElement;
  islNode: HTMLElement;
  validationNode: HTMLElement;
}

function widen(node: HTMLElement): void {
  node.classList.remove("card-span-3");
  node.classList.add("card-span-6");
}

export function createWorkbenchNodes(): WorkbenchNodes {
  const nodes: WorkbenchNodes = {
    schemes: detailPlaceholder("schemes", "冻结方案", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    caseNav: undefined,
    factorNav: undefined,
    workspace: detailPlaceholder("workspace", "工作区", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    modelCard: detailPlaceholder("model", "模型层级", DETAIL_VIEWS_PENDING_TEXT, "card-span-3"),
    geometry: detailPlaceholder("geometry", "方案几何", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    evidenceSection: detailPlaceholder("evidence", "证据", DETAIL_VIEWS_PENDING_TEXT, "card-span-3"),
    provenanceSection: detailPlaceholder("provenance", "来源", DETAIL_VIEWS_PENDING_TEXT, "card-span-3"),
    geometryExportHost: h("div", { className: "geometry-export-host", attrs: { id: "geometry-export" } }) as HTMLElement,
    provenanceExportHost: h("div", { className: "provenance-export-host", attrs: { id: "provenance-export" } }) as HTMLElement,
    gltfMounts: [],
    provenanceExportItems: [],
    accessNode: accessPlaceholder(ACCESS_VIEWS_PENDING_TEXT, "pending"),
    accessPlayback: null,
    referenceNode: deferredShell("reference-eclipse", "地影参考", "打开这一节时读取已发表的地影参考原文。", "reference-status"),
    factorsNode: auditViewsPlaceholder("factors", "只改一项", "打开对照层时读取已发表的单因素原文。", "pending"),
    casesNode: auditViewsPlaceholder("cases", "工况", "打开对照层时读取已发表的命名工况原文。", "pending"),
    ledgerNode: recordsPlaceholder("ledger", "瓦特账本", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    unchangedNode: recordsPlaceholder("unchanged", "不变的量", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    domainsNode: recordsPlaceholder("domains", "适用域", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    refinementNode: recordsPlaceholder("refinement", "一轨采样与时间细化", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-6"),
    otherValueNode: recordsPlaceholder("value-other", "对照量", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-3"),
    auxiliaryNode: recordsPlaceholder("value-auxiliary", "辅助输出", "打开账本与记录时读取已经发表的对照表。", "pending", "card-span-3"),
    notesCard: detailPlaceholder("notes", "命令行注释", DETAIL_VIEWS_PENDING_TEXT, "card-span-6"),
    imagingTrades: imagingPlaceholder(DETAIL_VIEWS_PENDING_TEXT, "pending"),
    compareLeadNode: compareLeadPlaceholder(COMPARE_LEAD_PENDING_TEXT, "pending"),
    launchNode: deferredShell("launch", "发射约束", "打开这一节时读取已发表的发射约束原文。", "launch-status"),
    coverageNode: deferredShell("coverage", "覆盖与重访", "打开这一节时读取已发表的覆盖与重访原文。", "coverage-status"),
    networkNode: deferredShell("conductance-network", "导热网络", "打开这一节时读取已发表的导热网络对照。", "network-status"),
    islNode: deferredShell("isl", "星间视线", "打开这一节时读取已发表的星间视线原文。", "isl-status"),
    validationNode: deferredShell(
      "validation",
      "验证清单",
      location.hash === "#validation" ? "正在读取验证清单原文…" : "打开这一节时读取已发表的验证清单原文。",
      "validation-status",
    ),
  };
  widen(nodes.launchNode);
  widen(nodes.coverageNode);
  widen(nodes.networkNode);
  widen(nodes.islNode);
  widen(nodes.validationNode);
  return nodes;
}
