import { createOnceLazyMount, lazyImport } from "./lazy-export-bind.ts";
import { createLoadGate } from "./load-gate.ts";
import { treeViewNeedsAccess, treeViewNeedsGltf } from "./main-view-state.ts";
import type { WorkbenchView } from "./render.ts";
import type { TreeView } from "./tree.ts";
import type { ViewportHandle } from "./viewport-load.ts";

const loadViewport = lazyImport(() => import("./viewport-load.ts"));

export function bindThreeViewports(view: WorkbenchView): (tree: TreeView) => void {
  const gltfGate = createLoadGate();
  const accessGate = createLoadGate();
  let gltfHandles: ViewportHandle[] = [];
  let accessHandle: ViewportHandle | null = null;
  let gltfMounted = false;
  let accessMounted = false;
  let gltfLoading = false;
  let accessLoading = false;
  let gltfModule: Promise<typeof import("./gltf-view.ts")> | undefined;
  let accessModule: Promise<typeof import("./access-view.ts")> | undefined;

  const loadGltfModule = (): Promise<typeof import("./gltf-view.ts")> => {
    gltfModule ??= import("./gltf-view.ts").catch((error: unknown) => {
      gltfModule = undefined;
      throw error;
    });
    return gltfModule;
  };
  const loadAccessModule = (): Promise<typeof import("./access-view.ts")> => {
    accessModule ??= import("./access-view.ts").catch((error: unknown) => {
      accessModule = undefined;
      throw error;
    });
    return accessModule;
  };

  const paintHosts = async (canvases: HTMLCanvasElement[], text: string, kind: "loading" | "error"): Promise<void> => {
    const viewport = await loadViewport();
    for (const canvas of canvases) {
      const host = viewport.viewportHost(canvas);
      if (host) viewport.showViewportFallback(host, text, kind);
    }
  };
  const clearHosts = async (canvases: HTMLCanvasElement[]): Promise<void> => {
    const viewport = await loadViewport();
    for (const canvas of canvases) {
      const host = viewport.viewportHost(canvas);
      if (host) viewport.clearViewportFallback(host);
    }
  };

  const releaseGltf = (): void => {
    gltfGate.cancel();
    for (const handle of gltfHandles) handle.dispose();
    gltfHandles = [];
    gltfMounted = false;
    gltfLoading = false;
    void clearHosts(view.gltf.map((mount) => mount.canvas));
  };
  const releaseAccess = (): void => {
    accessGate.cancel();
    accessHandle?.dispose();
    accessHandle = null;
    accessMounted = false;
    accessLoading = false;
    const canvas = view.accessPlayback?.mount.canvas;
    if (canvas) void clearHosts([canvas]);
  };

  const ensureGltf = async (): Promise<void> => {
    if (gltfMounted || gltfLoading) return;
    gltfLoading = true;
    const token = gltfGate.begin();
    try {
      await view.ensureDetailViews();
      if (view.gltf.length === 0) return;
      const viewport = await loadViewport();
      await paintHosts(view.gltf.map((mount) => mount.canvas), viewport.VIEWPORT_LOADING_TEXT, "loading");
      const mod = await loadGltfModule();
      if (!gltfGate.isCurrent(token)) return;
      const handles: ViewportHandle[] = [];
      for (const mount of view.gltf) {
        const handle = await mod.mountGltf(mount, { isCurrent: () => gltfGate.isCurrent(token) });
        if (!gltfGate.isCurrent(token)) {
          handle?.dispose();
          for (const item of handles) item.dispose();
          return;
        }
        if (handle) handles.push(handle);
      }
      gltfHandles = handles;
      gltfMounted = true;
    } catch {
      if (!gltfGate.isCurrent(token)) return;
      const failed = await loadViewport().catch(() => undefined);
      await paintHosts(view.gltf.map((mount) => mount.canvas), failed?.VIEWPORT_LOAD_FAILED_TEXT ?? "三维视口没有载入。已保留文字、表格与 SVG 视图可供查阅。", "error");
    } finally {
      if (gltfGate.isCurrent(token)) gltfLoading = false;
    }
  };

  const ensureAccess = async (): Promise<void> => {
    if (accessMounted || accessLoading) return;
    accessLoading = true;
    const token = accessGate.begin();
    try {
      await view.ensureAccessViews();
      if (!accessGate.isCurrent(token) || view.accessPlayback === null) return;
      const viewport = await loadViewport();
      await paintHosts([view.accessPlayback.mount.canvas], viewport.VIEWPORT_LOADING_TEXT, "loading");
      const mod = await loadAccessModule();
      if (!accessGate.isCurrent(token) || view.accessPlayback === null) return;
      const handle = await mod.mountAccess(view.accessPlayback.mount, view.accessPlayback.doc, {
        isCurrent: () => accessGate.isCurrent(token),
      });
      if (!accessGate.isCurrent(token)) {
        handle?.dispose();
        return;
      }
      accessHandle = handle;
      accessMounted = handle !== null;
    } catch {
      if (!accessGate.isCurrent(token)) return;
      const canvas = view.accessPlayback?.mount.canvas;
      const failed = await loadViewport().catch(() => undefined);
      if (canvas) await paintHosts([canvas], failed?.VIEWPORT_LOAD_FAILED_TEXT ?? "三维视口没有载入。已保留文字、表格与 SVG 视图可供查阅。", "error");
    } finally {
      if (accessGate.isCurrent(token)) accessLoading = false;
    }
  };

  const loadGeometryExportModule = lazyImport(() => import("./ui/geometry-export-bar.ts"));
  const ensureGeometryExport = createOnceLazyMount(async () => {
    await view.ensureDetailViews();
    const mod = await loadGeometryExportModule();
    mod.mountGeometryExportBar(view.geometryExportHost, view.geometryExport);
  });

  return (tree: TreeView): void => {
    if (treeViewNeedsGltf(tree)) {
      void ensureGltf();
      void ensureGeometryExport();
    } else releaseGltf();
    if (treeViewNeedsAccess(tree)) void ensureAccess();
    else releaseAccess();
  };
}
