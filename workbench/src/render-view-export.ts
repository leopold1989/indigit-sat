import type { WorkbenchView } from "./render-types.ts";
import type { WorkbenchViewHost } from "./render-view-types.ts";

/** 首屏工作台导出挂载点与已发表方案身份。只呈现夹具，不求解。 */

export function geometryExportPayload(host: WorkbenchViewHost): WorkbenchView["geometryExport"] {
  const { fixture, compare } = host;
  return {
    scheme_a: {
      scheme: fixture.scheme_a,
      id: compare.schemeA.id,
      frozen_identity: compare.schemeA.frozenIdentity,
      source_sha256: compare.schemeA.sourceSha256,
      gltf_path: fixture.gltf.scheme_a,
    },
    scheme_b: {
      scheme: fixture.scheme_b,
      id: compare.schemeB.id,
      frozen_identity: compare.schemeB.frozenIdentity,
      source_sha256: compare.schemeB.sourceSha256,
      gltf_path: fixture.gltf.scheme_b,
    },
  };
}

export function provenanceExportPayload(host: WorkbenchViewHost): WorkbenchView["provenanceExport"] {
  const { compare, nodes } = host;
  return {
    items: nodes.provenanceExportItems,
    scheme_a: {
      id: compare.schemeA.id,
      frozen_identity: compare.schemeA.frozenIdentity,
      source_sha256: compare.schemeA.sourceSha256,
    },
    scheme_b: {
      id: compare.schemeB.id,
      frozen_identity: compare.schemeB.frozenIdentity,
      source_sha256: compare.schemeB.sourceSha256,
    },
    output_marking: compare.outputMarking,
    scientific_status: compare.scientificStatus,
  };
}

export function queryExportHost(root: ParentNode, selector: string): HTMLElement | undefined {
  const hostEl = root.querySelector(selector);
  return hostEl instanceof HTMLElement ? hostEl : undefined;
}
