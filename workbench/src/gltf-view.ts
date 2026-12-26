import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import type { GltfMount } from "./gltf-mount.ts";
import { readGltfMeta } from "./gltf-meta.ts";
import { frame } from "./gltf-view-scene.ts";
import { createGltfHighlight } from "./gltf-view-highlight.ts";
import {
  applySchemePrefix,
  failMount,
  idleHandle,
  showReady,
  showWebGLUnavailable,
} from "./gltf-view-status.ts";
import { bindGltfViewportKeys } from "./gltf-view-keys.ts";
import { loadGltf } from "./load-gltf.ts";
import { byteMeter } from "./state-line.ts";
import { mountGltfViewportMesh } from "./gltf-view-mount-load.ts";
import { bindGltfViewportLifecycle } from "./gltf-view-mount-lifecycle.ts";
import { disposeObject3D } from "./three-dispose.ts";
import type { GltfMeta } from "./types.ts";
import {
  messageOf,
  mountStillCurrent,
  setViewportResetAvailable,
  viewportHost,
  type MountOptions,
  type ViewportHandle,
} from "./viewport-load.ts";
import { bindWebGLContext, probeWebGL } from "./webgl-guard.ts";

export type { GltfMount } from "./gltf-mount.ts";

export async function mountGltf(mount: GltfMount, options?: MountOptions): Promise<ViewportHandle | null> {
  void frame;
  void showReady;
  void byteMeter;
  void loadGltf;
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

  const loadContinues = await mountGltfViewportMesh({
    mount,
    meta,
    mountOptions: options,
    scene,
    camera,
    controls,
    host,
    draw,
    abort,
    disposed: () => disposed,
    highlight,
    setFit: (next) => {
      fit = next;
    },
    setFramed: (next) => {
      framed = next;
    },
    setParts: () => undefined,
    observer,
    renderer,
  });
  if (!loadContinues) {
    abort.abort();
    observer?.disconnect();
    controls.dispose();
    disposeObject3D(scene);
    renderer.dispose();
    return null;
  }

  return bindGltfViewportLifecycle({
    bindWebGLContext,
    mount,
    canvas: mount.canvas,
    host,
    scene,
    renderer,
    controls,
    observer,
    abort,
    highlight,
    resize,
    draw,
    getPaused: () => paused,
    setPaused: (next) => {
      paused = next;
    },
    getInteractive: () => interactive,
    setInteractive: (next) => {
      interactive = next;
    },
    isDisposed: () => disposed,
    setDisposed: (next) => {
      disposed = next;
    },
  });
}