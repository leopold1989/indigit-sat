import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { h } from "./dom.ts";
import type { GltfMount } from "./gltf-mount.ts";
import { readGltfMeta } from "./gltf-meta.ts";
import {
  bindPick,
  collectParts,
  frame,
  partCaption,
  type NamedPart,
} from "./gltf-view-scene.ts";
import { createGltfHighlight } from "./gltf-view-highlight.ts";
import {
  applySchemePrefix,
  failMount,
  idleHandle,
  showReady,
  showWebGLUnavailable,
} from "./gltf-view-status.ts";
import { loadGltf } from "./load-gltf.ts";
import { bindGltfViewportKeys } from "./gltf-view-keys.ts";
import { byteMeter } from "./state-line.ts";
import { disposeObject3D } from "./three-dispose.ts";
import type { GltfMeta } from "./types.ts";
import {
  WEBGL_CONTEXT_LOST_TEXT,
  clearViewportFallback,
  messageOf,
  mountStillCurrent,
  replaceCanvas,
  setViewportResetAvailable,
  showViewportFallback,
  viewportHost,
  type MountOptions,
  type ViewportHandle,
} from "./viewport-load.ts";
import { bindWebGLContext, probeWebGL } from "./webgl-guard.ts";

export type { GltfMount } from "./gltf-mount.ts";

export async function mountGltf(mount: GltfMount, options?: MountOptions): Promise<ViewportHandle | null> {
  if (!mountStillCurrent(options)) return null;

  let meta: GltfMeta;
  try {
    const response = await fetch(mount.url);
    if (!response.ok) throw new Error(`无法读取 ${mount.url}（${String(response.status)}）`);
    meta = readGltfMeta(await response.json());
  } catch (error) {
    if (!mountStillCurrent(options)) return null;
    failMount(mount, `glTF 没有载入。${messageOf(error)}`);
    return idleHandle(mount);
  }
  if (!mountStillCurrent(options)) return null;
  applySchemePrefix(mount, meta);
  setViewportResetAvailable(mount.reset, false);

  const host = viewportHost(mount.canvas);
  if (!probeWebGL()) {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
  }

  let renderer: THREE.WebGLRenderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas: mount.canvas, antialias: true, alpha: true });
  } catch {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
  }

  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
  renderer.setClearColor(0x000000, 0);
  renderer.outputColorSpace = THREE.SRGBColorSpace;

  const scene = new THREE.Scene();
  scene.background = null;
  const hemi = new THREE.HemisphereLight(0xeef0f3, 0x1a1d24, 0.9);
  const key = new THREE.DirectionalLight(0xffffff, 1.15);
  key.position.set(1.6, 2.2, 1.4);
  scene.add(hemi, key);

  const camera = new THREE.PerspectiveCamera(35, 1, 0.01, 100);
  const controls = new OrbitControls(camera, mount.canvas);
  controls.enableDamping = false;
  let paused = false;
  let disposed = false;
  const draw = (): void => {
    if (disposed || paused) return;
    renderer.render(scene, camera);
  };
  controls.addEventListener("change", draw);

  const view = mount.canvas.parentElement;
  const resize = (): void => {
    const width = Math.max(1, view?.clientWidth ?? mount.canvas.clientWidth);
    const height = Math.max(1, view?.clientHeight ?? 320);
    renderer.setSize(width, height, false);
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    draw();
  };
  resize();
  const observer = view ? new ResizeObserver(() => resize()) : null;
  if (view && observer) observer.observe(view);

  const highlight = createGltfHighlight({
    draw,
    isDisposed: () => disposed,
    isPaused: () => paused,
  });

  let fit = (): void => undefined;
  let parts: NamedPart[] = [];
  const selectPrefix = (prefixButton: HTMLButtonElement): void => {
    highlight.selectPrefix(prefixButton, parts, draw);
  };
  const selectPart = (prefixButton: HTMLButtonElement, part: NamedPart): void => {
    highlight.selectPart(prefixButton, part, parts, draw);
  };

  const abort = new AbortController();
  let interactive = true;
  let framed = false;
  bindGltfViewportKeys({
    mount,
    abort,
    fit: () => fit(),
    draw,
    isInteractive: () => interactive && !paused && !disposed,
    isFramed: () => framed,
  });
  const meshMeter = byteMeter(mount.status, "网格已接收字节");
  try {
    const gltf = await loadGltf(mount.url, meshMeter.report);
    if (!mountStillCurrent(options) || disposed) {
      abort.abort();
      disposeObject3D(gltf.scene);
      meshMeter.remove();
      observer?.disconnect();
      controls.dispose();
      renderer.dispose();
      return null;
    }
    scene.add(gltf.scene);
    fit = frame(gltf.scene, camera, controls);
    fit();
    framed = true;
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
  } catch (error) {
    if (!mountStillCurrent(options) || disposed) {
      abort.abort();
      meshMeter.remove();
      observer?.disconnect();
      controls.dispose();
      renderer.dispose();
      return null;
    }
    failMount(mount, `Three.js 没有显示网格。${messageOf(error)}`);
  } finally {
    meshMeter.remove();
  }

  const themeObserver = new MutationObserver(() => {
    highlight.syncThemeColor();
    draw();
  });
  themeObserver.observe(document.body, { attributes: true, attributeFilter: ["class"] });

  const context = bindWebGLContext(mount.canvas, {
    onLost: () => {
      paused = true;
      interactive = false;
      highlight.stopHighlightFade();
      setViewportResetAvailable(mount.reset, false);
      if (host) showViewportFallback(host, WEBGL_CONTEXT_LOST_TEXT, "error");
    },
    onRestored: () => {
      paused = false;
      interactive = true;
      setViewportResetAvailable(mount.reset, true);
      if (host) clearViewportFallback(host);
      resize();
    },
  });

  const onPageHide = (): void => {
    dispose();
  };
  window.addEventListener("pagehide", onPageHide);

  const dispose = (): void => {
    if (disposed) return;
    disposed = true;
    paused = true;
    abort.abort();
    window.removeEventListener("pagehide", onPageHide);
    context.unbind();
    observer?.disconnect();
    themeObserver.disconnect();
    highlight.stopHighlightFade();
    highlight.clearHighlight();
    controls.dispose();
    disposeObject3D(scene);
    renderer.dispose();
    if (host) clearViewportFallback(host);
    mount.resetStatus.textContent = "";
    mount.canvas = replaceCanvas(mount.canvas);
  };

  return { dispose };
}
