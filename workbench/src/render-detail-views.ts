/**
 * 非首屏详情视图：只在打开方案几何、来源、证据、冻结方案、区域成像或地影参考时载入。
 * 只呈现已经发表的夹具。浏览器不求解。
 * 源码由 render-detail-geometry.ts、render-detail-basis.ts、render-detail-schemes.ts、
 * render-detail-chrome.ts 与 render-detail-imaging.ts 组装。
 */

import { buildEvidence } from "./evidence.ts";
import type { GltfMount } from "./gltf-mount.ts";
import { buildProvenance } from "./provenance.ts";
import { buildEvidenceSection, buildProvenanceSection } from "./render-detail-basis.ts";
import { buildModelCard, buildNotesCard, buildWorkspace } from "./render-detail-chrome.ts";
import { buildGeometryViews } from "./render-detail-geometry.ts";
import { buildSchemesSection } from "./render-detail-schemes.ts";
import type { ParsedCompare, ProvenanceItem, ScreenFixture } from "./types.ts";

export { buildImagingTrades } from "./render-detail-imaging.ts";
export { referenceLoaded, referenceFailed } from "./render-detail-chrome.ts";

export interface DetailViews {
  geometry: HTMLElement;
  mountA: GltfMount;
  mountB: GltfMount;
  geometryExportHost: HTMLElement;
  provenanceSection: HTMLElement;
  evidenceSection: HTMLElement;
  provenanceExportHost: HTMLElement;
  provenance: ProvenanceItem[];
  schemes: HTMLElement;
  notesCard: HTMLElement;
  modelCard: HTMLElement;
  workspace: HTMLElement;
  caseNav: HTMLElement;
  factorNav: HTMLElement;
}

export function buildDetailViews(fixture: ScreenFixture, compare: ParsedCompare): DetailViews {
  const provenance = buildProvenance(fixture);
  const evidence = buildEvidence(fixture);
  const geometryViews = buildGeometryViews(fixture, compare);
  const provenanceViews = buildProvenanceSection(fixture, provenance);
  const workspaceViews = buildWorkspace();
  return {
    geometry: geometryViews.geometry,
    mountA: geometryViews.mountA,
    mountB: geometryViews.mountB,
    geometryExportHost: geometryViews.geometryExportHost,
    provenanceSection: provenanceViews.provenanceSection,
    evidenceSection: buildEvidenceSection(evidence),
    provenanceExportHost: provenanceViews.provenanceExportHost,
    provenance,
    schemes: buildSchemesSection(fixture, compare),
    notesCard: buildNotesCard(fixture, compare),
    modelCard: buildModelCard(),
    workspace: workspaceViews.workspace,
    caseNav: workspaceViews.caseNav,
    factorNav: workspaceViews.factorNav,
  };
}
