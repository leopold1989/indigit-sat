import type { GltfMount } from "./gltf-mount.ts";
import { COLOR_NOTE, GEOMETRY_AUTHORITY_NOTE, GEOMETRY_VIEWPORT_HONESTY_NOTE, VIEWPORT_LIGHT_NOTE } from "./labels.ts";
import { markReadout, stateLine } from "./state-line.ts";
import type { GltfMeta } from "./types.ts";
import {
  WEBGL_UNAVAILABLE_TEXT,
  idleViewportHandle,
  setViewportResetAvailable,
  showViewportFallback,
  type ViewportHandle,
} from "./viewport-load.ts";

export function showWebGLUnavailable(mount: GltfMount, host: HTMLElement | null): void {
  markReadout(mount.status, "error", WEBGL_UNAVAILABLE_TEXT);
  mount.nodes.replaceChildren(stateLine("视口不可用", WEBGL_UNAVAILABLE_TEXT, "error"));
  setViewportResetAvailable(mount.reset, false);
  if (host) showViewportFallback(host, WEBGL_UNAVAILABLE_TEXT, "error");
}

export function idleHandle(mount: GltfMount): ViewportHandle {
  return idleViewportHandle(mount.canvas);
}

export function applySchemePrefix(mount: GltfMount, meta: GltfMeta): void {
  if (meta.schemeId === "缺失") return;
  mount.title.textContent = meta.schemeId;
  if (meta.schemeId === mount.requestedSchemeId) {
    mount.prefixNote.replaceChildren();
    mount.prefixNote.hidden = true;
    return;
  }
  mount.prefixNote.hidden = false;
  mount.prefixNote.replaceChildren(stateLine(
    "前缀不一致",
    `文件里的方案前缀是 ${meta.schemeId}。打开这个视口时用的前缀是 ${mount.requestedSchemeId || "缺失"}。`,
    "stale",
  ));
}

export function gltfReadyStatusLines(meta: GltfMeta): string[] {
  return [
    `scientific_status ${meta.scientificStatus}`,
    `output_marking ${meta.outputMarking}`,
    `geometry_authority ${meta.geometryAuthority}`,
    `scheme_id ${meta.schemeId}`,
    `frozen_identity ${meta.frozenIdentity}`,
    `model_id ${meta.modelId}`,
    `units ${meta.units}`,
    meta.bodyFrame,
    meta.axisMap,
    GEOMETRY_AUTHORITY_NOTE,
    VIEWPORT_LIGHT_NOTE,
    GEOMETRY_VIEWPORT_HONESTY_NOTE,
    COLOR_NOTE,
    meta.colorNote,
  ];
}

export function showReady(mount: GltfMount, meta: GltfMeta): void {
  markReadout(mount.status, "ready", gltfReadyStatusLines(meta).join("\n"));
  const materials = meta.materialNames.length > 0 ? meta.materialNames.join("、") : "缺失";
  mount.legend.textContent = `材质：${materials}。`;
}

export function failMount(mount: GltfMount, message: string): void {
  markReadout(mount.status, "error", `读取失败。${message}`);
  mount.nodes.replaceChildren(stateLine("读取失败", message, "error"));
  setViewportResetAvailable(mount.reset, false);
}
