import type * as THREE from "three";
import type { OrbitControls } from "three/addons/controls/OrbitControls.js";
import type { GltfMount } from "./gltf-mount.ts";
import type { createGltfHighlight } from "./gltf-view-highlight.ts";
import { disposeObject3D } from "./three-dispose.ts";
import {
  WEBGL_CONTEXT_LOST_TEXT,
  clearViewportFallback,
  replaceCanvas,
  setViewportResetAvailable,
  showViewportFallback,
  type ViewportHandle,
} from "./viewport-load.ts";
import { bindWebGLContext } from "./webgl-guard.ts";

export function bindGltfViewportLifecycle(options: {
  bindWebGLContext: typeof bindWebGLContext;
  mount: GltfMount;
  canvas: HTMLCanvasElement;
  host: HTMLElement | null;
  scene: THREE.Scene;
  renderer: THREE.WebGLRenderer;
  controls: OrbitControls;
  observer: ResizeObserver | null;
  abort: AbortController;
  highlight: ReturnType<typeof createGltfHighlight>;
  resize: () => void;
  draw: () => void;
  getPaused: () => boolean;
  setPaused: (paused: boolean) => void;
  getInteractive: () => boolean;
  setInteractive: (interactive: boolean) => void;
  isDisposed: () => boolean;
  setDisposed: (disposed: boolean) => void;
}): ViewportHandle {
  const {
    mount,
    canvas,
    host,
    scene,
    renderer,
    controls,
    observer,
    abort,
    highlight,
    resize,
    setPaused,
    setInteractive,
    isDisposed,
    setDisposed,
    bindWebGLContext: bindContext,
  } = options;

  const themeObserver = new MutationObserver(() => {
    highlight.syncThemeColor();
    options.draw();
  });
  themeObserver.observe(document.body, { attributes: true, attributeFilter: ["class"] });

  const context = bindContext(canvas, {
    onLost: () => {
      setPaused(true);
      setInteractive(false);
      highlight.stopHighlightFade();
      setViewportResetAvailable(mount.reset, false);
      if (host) showViewportFallback(host, WEBGL_CONTEXT_LOST_TEXT, "error");
    },
    onRestored: () => {
      setPaused(false);
      setInteractive(true);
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
    if (isDisposed()) return;
    setDisposed(true);
    setPaused(true);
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