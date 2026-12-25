import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { h } from "./dom.ts";
import type { GltfMount } from "./gltf-mount.ts";
import { readGltfMeta } from "./gltf-meta.ts";
import { loadGltf } from "./load-gltf.ts";
import { COLOR_NOTE, GEOMETRY_AUTHORITY_NOTE, VIEWPORT_LIGHT_NOTE } from "./labels.ts";
import { byteMeter, markReadout, stateLine } from "./state-line.ts";
import { disposeObject3D } from "./three-dispose.ts";
import type { GltfMeta } from "./types.ts";
import {
  WEBGL_CONTEXT_LOST_TEXT,
  WEBGL_UNAVAILABLE_TEXT,
  clearViewportFallback,
  mountStillCurrent,
  replaceCanvas,
  showViewportFallback,
  viewportHost,
  type MountOptions,
  type ViewportHandle,
} from "./viewport-load.ts";
import { bindWebGLContext, probeWebGL } from "./webgl-guard.ts";

export type { GltfMount } from "./gltf-mount.ts";

interface NamedPart {
  name: string;
  meshes: THREE.Mesh[];
  button: HTMLButtonElement;
}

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

  const highlights: THREE.LineSegments[] = [];
  let edgeMaterial: THREE.LineBasicMaterial | null = null;
  let highlightFade = 0;
  const stopHighlightFade = (): void => {
    if (highlightFade !== 0) cancelAnimationFrame(highlightFade);
    highlightFade = 0;
  };
  const clearHighlight = (): void => {
    stopHighlightFade();
    for (const line of highlights) {
      line.removeFromParent();
      line.geometry.dispose();
    }
    highlights.length = 0;
    edgeMaterial?.dispose();
    edgeMaterial = null;
  };
  const fadeHighlight = (material: THREE.LineBasicMaterial): void => {
    stopHighlightFade();
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      material.opacity = 1;
      draw();
      return;
    }
    material.opacity = 0;
    const start = performance.now();
    const step = (now: number): void => {
      if (disposed || paused) {
        highlightFade = 0;
        return;
      }
      const t = Math.min(1, (now - start) / 150);
      material.opacity = t;
      draw();
      highlightFade = t < 1 ? requestAnimationFrame(step) : 0;
    };
    highlightFade = requestAnimationFrame(step);
  };
  const highlightMeshes = (meshes: readonly THREE.Mesh[]): void => {
    clearHighlight();
    edgeMaterial = new THREE.LineBasicMaterial({
      color: selectionHex(),
      depthTest: false,
      depthWrite: false,
      transparent: true,
      opacity: 0,
    });
    for (const mesh of meshes) {
      const edges = new THREE.EdgesGeometry(mesh.geometry);
      const line = new THREE.LineSegments(edges, edgeMaterial);
      line.renderOrder = 10;
      mesh.add(line);
      highlights.push(line);
    }
    fadeHighlight(edgeMaterial);
  };

  let fit = (): void => undefined;
  let parts: NamedPart[] = [];
  const selectPrefix = (prefixButton: HTMLButtonElement): void => {
    clearHighlight();
    prefixButton.setAttribute("aria-current", "true");
    for (const part of parts) part.button.removeAttribute("aria-current");
    draw();
  };
  const selectPart = (prefixButton: HTMLButtonElement, part: NamedPart): void => {
    highlightMeshes(part.meshes);
    prefixButton.removeAttribute("aria-current");
    for (const item of parts) {
      if (item === part) item.button.setAttribute("aria-current", "true");
      else item.button.removeAttribute("aria-current");
    }
    draw();
  };

  const abort = new AbortController();
  const meshMeter = byteMeter(mount.status, "网格已接收字节");
  try {
    const gltf = await loadGltf(mount.url, meshMeter.report);
    if (!mountStillCurrent(options) || disposed) {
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

  const onReset = (): void => {
    fit();
    draw();
  };
  mount.reset.addEventListener("click", onReset, { signal: abort.signal });

  const themeObserver = new MutationObserver(() => {
    if (edgeMaterial) edgeMaterial.color.set(selectionHex());
    draw();
  });
  themeObserver.observe(document.body, { attributes: true, attributeFilter: ["class"] });

  const context = bindWebGLContext(mount.canvas, {
    onLost: () => {
      paused = true;
      stopHighlightFade();
      if (host) showViewportFallback(host, WEBGL_CONTEXT_LOST_TEXT, "error");
    },
    onRestored: () => {
      paused = false;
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
    stopHighlightFade();
    clearHighlight();
    controls.dispose();
    disposeObject3D(scene);
    renderer.dispose();
    if (host) clearViewportFallback(host);
    mount.canvas = replaceCanvas(mount.canvas);
  };

  return { dispose };
}

function showWebGLUnavailable(mount: GltfMount, host: HTMLElement | null): void {
  markReadout(mount.status, "error", WEBGL_UNAVAILABLE_TEXT);
  mount.nodes.replaceChildren(stateLine("视口不可用", WEBGL_UNAVAILABLE_TEXT, "error"));
  mount.reset.disabled = true;
  if (host) showViewportFallback(host, WEBGL_UNAVAILABLE_TEXT, "error");
}

function idleHandle(mount: GltfMount): ViewportHandle {
  return {
    dispose() {
      const host = viewportHost(mount.canvas);
      if (host) clearViewportFallback(host);
    },
  };
}

function bindPick(
  canvas: HTMLCanvasElement,
  camera: THREE.PerspectiveCamera,
  parts: readonly NamedPart[],
  selectPrefix: () => void,
  selectPart: (part: NamedPart) => void,
  signal: AbortSignal,
): void {
  const raycaster = new THREE.Raycaster();
  const pointer = new THREE.Vector2();
  let originX = 0;
  let originY = 0;
  let dragged = false;
  canvas.addEventListener("pointerdown", (event) => {
    originX = event.clientX;
    originY = event.clientY;
    dragged = false;
  }, { signal });
  canvas.addEventListener("pointermove", (event) => {
    if (event.buttons === 0) return;
    if (Math.hypot(event.clientX - originX, event.clientY - originY) > 5) dragged = true;
  }, { signal });
  canvas.addEventListener("pointerup", (event) => {
    if (dragged) return;
    const rect = canvas.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return;
    pointer.x = ((event.clientX - rect.left) / rect.width) * 2 - 1;
    pointer.y = -((event.clientY - rect.top) / rect.height) * 2 + 1;
    raycaster.setFromCamera(pointer, camera);
    const meshes = parts.flatMap((part) => part.meshes);
    const hit = raycaster.intersectObjects(meshes, false)[0]?.object;
    if (!(hit instanceof THREE.Mesh)) {
      selectPrefix();
      return;
    }
    const part = parts.find((item) => item.meshes.includes(hit));
    if (part === undefined) selectPrefix();
    else selectPart(part);
  }, { signal });
}

function collectParts(root: THREE.Object3D): { name: string; meshes: THREE.Mesh[] }[] {
  const order: string[] = [];
  const groups = new Map<string, THREE.Mesh[]>();
  root.traverse((obj) => {
    if (!(obj instanceof THREE.Mesh) || obj.name.length === 0) return;
    const existing = groups.get(obj.name);
    if (existing === undefined) {
      order.push(obj.name);
      groups.set(obj.name, [obj]);
    } else {
      existing.push(obj);
    }
  });
  return order.map((name) => ({ name, meshes: groups.get(name) ?? [] }));
}

/** 只给已发表节点名配中文角色。不认识的名字保持原样。 */
function partCaption(name: string): string {
  if (name === "body") return "本体 · body";
  if (name === "wing_pos_y" || name === "wing_neg_y") return `帆板 · ${name}`;
  if (name === "zenith_radiator") return `散热面 · ${name}`;
  return name;
}

function selectionHex(): number {
  const raw = getComputedStyle(document.body).getPropertyValue("--text").trim();
  return new THREE.Color(raw.length > 0 ? raw : "#14161A").getHex();
}

function applySchemePrefix(mount: GltfMount, meta: GltfMeta): void {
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

function showReady(mount: GltfMount, meta: GltfMeta): void {
  const lines = [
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
    COLOR_NOTE,
    meta.colorNote,
  ];
  markReadout(mount.status, "ready", lines.join("\n"));
  const materials = meta.materialNames.length > 0 ? meta.materialNames.join("、") : "缺失";
  mount.legend.textContent = `材质：${materials}。`;
}

function failMount(mount: GltfMount, message: string): void {
  markReadout(mount.status, "error", `读取失败。${message}`);
  mount.nodes.replaceChildren(stateLine("读取失败", message, "error"));
  mount.reset.disabled = true;
}

function frame(root: THREE.Object3D, camera: THREE.PerspectiveCamera, controls: OrbitControls): () => void {
  const box = new THREE.Box3().setFromObject(root);
  const size = box.getSize(new THREE.Vector3());
  const center = box.getCenter(new THREE.Vector3());
  const radius = Math.max(size.x, size.y, size.z, 0.05) * 0.5;
  const offset = new THREE.Vector3(radius * 3.2, radius * 2.1, radius * 3.5);
  return () => {
    camera.near = Math.max(radius / 80, 0.001);
    camera.far = Math.max(radius * 40, 10);
    camera.position.copy(center).add(offset);
    camera.lookAt(center);
    camera.updateProjectionMatrix();
    controls.target.copy(center);
    controls.update();
  };
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : "未知错误";
}
