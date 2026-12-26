import {
  VIEWPORT_RESET_ANNOUNCEMENT,
  resetAccessCameraPreset,
  shouldResetViewportOnKey,
} from "./viewport-camera.ts";
import { isEditableShortcutTarget, shortcutDialogOpen, shortcutTargetFromEvent } from "./ui/shortcut-help.ts";
import type { AccessMount } from "./render-access.ts";
import type { CameraPreset } from "./access-view-math.ts";

export function bindAccessViewportKeys(options: {
  mount: AccessMount;
  abort: AbortController;
  draw: () => void;
  togglePlay: () => void;
  seekBySample: (delta: number) => void;
  getCameraPreset: () => CameraPreset;
  setCameraPreset: (preset: CameraPreset) => void;
  isInteractive: () => boolean;
  isDisposed: () => boolean;
  isPaused: () => boolean;
}): void {
  const setCamera = (preset: CameraPreset): void => {
    if (options.isDisposed() || options.isPaused() || !options.isInteractive()) return;
    options.setCameraPreset(preset);
    options.draw();
  };
  const resetCamera = (): void => {
    if (options.isDisposed() || options.isPaused() || !options.isInteractive() || options.mount.cameraReset.hidden || options.mount.cameraReset.disabled) return;
    try {
      setCamera(resetAccessCameraPreset(options.getCameraPreset()));
      options.mount.resetStatus.textContent = VIEWPORT_RESET_ANNOUNCEMENT;
    } catch {
      // 降级模式下保持只读，不抛到页面。
    }
  };
  options.mount.cameraWide.addEventListener("click", () => setCamera("wide"), { signal: options.abort.signal });
  options.mount.cameraSatellite.addEventListener("click", () => setCamera("satellite"), { signal: options.abort.signal });
  options.mount.cameraReset.addEventListener("click", resetCamera, { signal: options.abort.signal });
  const keysRoot = options.mount.playbackKeys;
  const onAccessKey = (event: KeyboardEvent): void => {
    if (event.altKey || event.ctrlKey || event.metaKey) return;
    if (shortcutDialogOpen()) return;
    const target = shortcutTargetFromEvent(event);
    if (isEditableShortcutTarget(target)) return;
    const active = document.activeElement;
    const viewportFocused = active === options.mount.viewport || options.mount.viewport.contains(active);
    if (shouldResetViewportOnKey({
      key: event.key,
      ctrlKey: event.ctrlKey,
      metaKey: event.metaKey,
      altKey: event.altKey,
      target,
      viewportFocused,
      shortcutDialogOpen: shortcutDialogOpen(),
      interactive: options.isInteractive() && !options.isPaused() && !options.isDisposed(),
    })) {
      event.preventDefault();
      resetCamera();
      return;
    }
    if (!(active instanceof Node) || (!keysRoot.contains(active) && active !== options.mount.viewport && !options.mount.viewport.contains(active))) return;
    if (event.key === " " || event.code === "Space") {
      if (active instanceof HTMLButtonElement || active instanceof HTMLAnchorElement) return;
      event.preventDefault();
      options.togglePlay();
      return;
    }
    if (event.key === "ArrowLeft") {
      event.preventDefault();
      options.seekBySample(-1);
      return;
    }
    if (event.key === "ArrowRight") {
      event.preventDefault();
      options.seekBySample(1);
    }
  };
  keysRoot.addEventListener("keydown", onAccessKey, { signal: options.abort.signal });
}
