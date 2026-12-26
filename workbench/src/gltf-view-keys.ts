import {
  VIEWPORT_RESET_ANNOUNCEMENT,
  shouldResetViewportOnKey,
} from "./viewport-camera.ts";
import { isEditableShortcutTarget, shortcutDialogOpen, shortcutTargetFromEvent } from "./ui/shortcut-help.ts";
import type { GltfMount } from "./gltf-mount.ts";

export function bindGltfViewportKeys(options: {
  mount: GltfMount;
  abort: AbortController;
  fit: () => void;
  draw: () => void;
  isInteractive: () => boolean;
  isFramed: () => boolean;
}): void {
  const announceReset = (): void => {
    options.mount.resetStatus.textContent = VIEWPORT_RESET_ANNOUNCEMENT;
  };
  const onReset = (): void => {
    if (!options.isInteractive() || !options.isFramed() || options.mount.reset.hidden || options.mount.reset.disabled) return;
    try {
      options.fit();
      options.draw();
      announceReset();
    } catch {
      // 降级或尚未取景时保持只读，不抛到页面。
    }
  };
  const onViewportKey = (event: KeyboardEvent): void => {
    const target = shortcutTargetFromEvent(event);
    if (!shouldResetViewportOnKey({
      key: event.key,
      ctrlKey: event.ctrlKey,
      metaKey: event.metaKey,
      altKey: event.altKey,
      target,
      viewportFocused: document.activeElement === options.mount.viewport || options.mount.viewport.contains(document.activeElement),
      shortcutDialogOpen: shortcutDialogOpen(),
      interactive: options.isInteractive(),
    })) {
      return;
    }
    if (isEditableShortcutTarget(target)) return;
    event.preventDefault();
    onReset();
  };
  options.mount.reset.addEventListener("click", onReset, { signal: options.abort.signal });
  options.mount.viewport.addEventListener("keydown", onViewportKey, { signal: options.abort.signal });
}
