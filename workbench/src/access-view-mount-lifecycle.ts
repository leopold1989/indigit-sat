import type { Scene, WebGLRenderer } from "three";
import type { AccessMount } from "./render-access.ts";
import { disposeObject3D } from "./three-dispose.ts";
import {
  WEBGL_CONTEXT_LOST_TEXT,
  clearViewportFallback,
  replaceCanvas,
  setViewportResetAvailable,
  showViewportFallback,
  type ViewportHandle,
} from "./viewport-load.ts";
export function bindAccessViewportLifecycle(options: {
  bindWebGLContext: (
    canvas: HTMLCanvasElement,
    handlers: { onLost: () => void; onRestored: () => void },
  ) => { unbind: () => void };
  mount: AccessMount;
  canvas: HTMLCanvasElement;
  host: HTMLElement | null;
  scene: Scene;
  renderer: WebGLRenderer;
  observer: ResizeObserver | null;
  abort: AbortController;
  stopReduceTimer: () => void;
  resize: () => void;
  play: () => void;
  getClockPlaying: () => boolean;
  setClockPlaying: (playing: boolean) => void;
  setClockLoop: (loop: boolean) => void;
  pause: () => void;
  setPaused: (paused: boolean) => void;
  setInteractive: (interactive: boolean) => void;
  getResumePlay: () => boolean;
  setResumePlay: (resume: boolean) => void;
  isDisposed: () => boolean;
  setDisposed: (disposed: boolean) => void;
}): ViewportHandle {
  const {
    mount,
    canvas,
    host,
    scene,
    renderer,
    observer,
    abort,
    stopReduceTimer,
    resize,
    play,
    getClockPlaying,
    setClockPlaying,
    setClockLoop,
    pause,
    setPaused,
    setInteractive,
    getResumePlay,
    setResumePlay,
    isDisposed,
    setDisposed,
    bindWebGLContext,
  } = options;

  const context = bindWebGLContext(canvas, {
    onLost: () => {
      setResumePlay(getClockPlaying());
      pause();
      setPaused(true);
      setInteractive(false);
      setViewportResetAvailable(mount.cameraGroup, false);
      if (host) showViewportFallback(host, WEBGL_CONTEXT_LOST_TEXT, "error");
    },
    onRestored: () => {
      setPaused(false);
      setInteractive(true);
      setViewportResetAvailable(mount.cameraGroup, true);
      if (host) clearViewportFallback(host);
      resize();
      if (getResumePlay()) play();
      setResumePlay(false);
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
    setClockPlaying(false);
    setClockLoop(false);
    stopReduceTimer();
    abort.abort();
    window.removeEventListener("pagehide", onPageHide);
    context.unbind();
    observer?.disconnect();
    disposeObject3D(scene);
    renderer.dispose();
    if (host) clearViewportFallback(host);
    mount.resetStatus.textContent = "";
    mount.canvas = replaceCanvas(mount.canvas);
  };

  return { dispose };
}