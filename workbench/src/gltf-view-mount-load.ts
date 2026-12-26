import * as THREE from "three";
import type { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { h } from "./dom.ts";
import type { GltfMount } from "./gltf-mount.ts";
import {
  bindPick,
  collectParts,
  frame,
  partCaption,
  type NamedPart,
} from "./gltf-view-scene.ts";
import type { createGltfHighlight } from "./gltf-view-highlight.ts";
import { failMount, showReady } from "./gltf-view-status.ts";
import { loadGltf } from "./load-gltf.ts";
import { byteMeter } from "./state-line.ts";
import { disposeObject3D } from "./three-dispose.ts";
import type { GltfMeta } from "./types.ts";
import {
  clearViewportFallback,
  messageOf,
  mountStillCurrent,
  setViewportResetAvailable,
  type MountOptions,
} from "./viewport-load.ts";

export async function mountGltfViewportMesh(options: {
  mount: GltfMount;
  meta: GltfMeta;
  mountOptions?: MountOptions;
  scene: THREE.Scene;
  camera: THREE.PerspectiveCamera;
  controls: OrbitControls;
  host: HTMLElement | null;
  draw: () => void;
  abort: AbortController;
  disposed: () => boolean;
  highlight: ReturnType<typeof createGltfHighlight>;
  setFit: (fit: () => void) => void;
  setFramed: (framed: boolean) => void;
  setParts: (parts: NamedPart[]) => void;
  observer: ResizeObserver | null;
  renderer: THREE.WebGLRenderer;
}): Promise<boolean> {
  const {
    mount,
    meta,
    mountOptions,
    scene,
    camera,
    controls,
    host,
    draw,
    abort,
    disposed,
    highlight,
    setFit,
    setFramed,
    setParts,
    observer,
    renderer,
  } = options;

  let parts: NamedPart[] = [];
  const selectPrefix = (prefixButton: HTMLButtonElement): void => {
    highlight.selectPrefix(prefixButton, parts, draw);
  };
  const selectPart = (prefixButton: HTMLButtonElement, part: NamedPart): void => {
    highlight.selectPart(prefixButton, part, parts, draw);
  };

  const meshMeter = byteMeter(mount.status, "网格已接收字节");
  try {
    const gltf = await loadGltf(mount.url, meshMeter.report);
    if (!mountStillCurrent(mountOptions) || disposed()) {
      abort.abort();
      disposeObject3D(gltf.scene);
      meshMeter.remove();
      observer?.disconnect();
      controls.dispose();
      renderer.dispose();
      return false;
    }
    scene.add(gltf.scene);
    const fit = frame(gltf.scene, camera, controls);
    setFit(() => fit());
    fit();
    setFramed(true);
    setViewportResetAvailable(mount.reset, true);
    const viewName = mount.title.textContent ?? mount.requestedSchemeId;
    const prefixButton = h("button", {
      text: viewName,
      attrs: { type: "button", "aria-current": "true", "aria-label": `当前视图 ${viewName}` },
    });
    parts = collectParts(gltf.scene).map((part) => {
      const button = h("button", {
        text: partCaption(part.name),
        attrs: { type: "button" },
      });
      const named: NamedPart = { name: part.name, meshes: part.meshes, button };
      button.addEventListener("click", () => {
        selectPart(prefixButton, named);
      }, { signal: abort.signal });
      return named;
    });
    prefixButton.addEventListener("click", () => {
      selectPrefix(prefixButton);
    }, { signal: abort.signal });
    const children: Node[] = [prefixButton, ...parts.map((part) => part.button)];
    if (parts.length === 0) {
      children.push(h("p", { className: "card-note", text: "没有已发表的命名网格。" }));
    }
    mount.nodes.replaceChildren(...children);
    showReady(mount, meta);
    if (host) clearViewportFallback(host);
    draw();
    bindPick(mount.canvas, camera, parts, () => {
      selectPrefix(prefixButton);
    }, (part) => {
      selectPart(prefixButton, part);
    }, abort.signal);
    setParts(parts);
  } catch (error) {
    if (!mountStillCurrent(mountOptions) || disposed()) {
      abort.abort();
      meshMeter.remove();
      observer?.disconnect();
      controls.dispose();
      renderer.dispose();
      return false;
    }
    failMount(mount, `Three.js 没有显示网格。${messageOf(error)}`);
  } finally {
    meshMeter.remove();
  }
  return true;
}