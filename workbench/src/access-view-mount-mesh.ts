import type { loadGltf } from "./load-gltf.ts";
import type { AccessMount } from "./render-access.ts";
import { disposeObject3D } from "./three-dispose.ts";
import { messageOf, mountStillCurrent, type MountOptions } from "./viewport-load.ts";
import type { Group, Scene, WebGLRenderer } from "three";

export async function loadAccessViewportMesh(options: {
  mount: AccessMount;
  satellite: Group;
  meshReady: { current: boolean };
  draw: () => void;
  disposed: () => boolean;
  mountOptions?: MountOptions;
  scene: Scene;
  renderer: WebGLRenderer;
  abort: AbortController;
  observer: ResizeObserver | null;
  stopReduceTimer: () => void;
  byteMeter: (host: HTMLElement, label: string) => { report: (loaded: number, total: number) => void; remove: () => void };
  loadGltf: typeof loadGltf;
}): Promise<boolean> {
  const {
    mount,
    satellite,
    meshReady,
    draw,
    disposed,
    mountOptions,
    scene,
    renderer,
    abort,
    observer,
    stopReduceTimer,
    byteMeter,
    loadGltf,
  } = options;
  const meshMeter = byteMeter(mount.status, "网格已接收字节");
  try {
    const gltf = await loadGltf(mount.gltfUrl, meshMeter.report);
    if (!mountStillCurrent(mountOptions) || disposed()) {
      disposeObject3D(gltf.scene);
      meshMeter.remove();
      abort.abort();
      observer?.disconnect();
      stopReduceTimer();
      disposeObject3D(scene);
      renderer.dispose();
      return false;
    }
    satellite.add(gltf.scene);
    meshReady.current = true;
    draw();
  } catch (error) {
    if (!mountStillCurrent(mountOptions) || disposed()) {
      meshMeter.remove();
      abort.abort();
      observer?.disconnect();
      stopReduceTimer();
      disposeObject3D(scene);
      renderer.dispose();
      return false;
    }
    mount.status.dataset.state = "error";
    mount.status.textContent += `\n读取失败。网格没有载入。${messageOf(error)} 轨道和采样仍可播放。`;
  } finally {
    meshMeter.remove();
  }
  return true;
}