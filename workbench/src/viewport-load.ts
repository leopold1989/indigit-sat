import { treeViewFromHash, type TreeView } from "./tree.ts";

export interface ViewportHandle {
  dispose: () => void;
}

export interface MountOptions {
  isCurrent?: () => boolean;
}

export function mountStillCurrent(options?: MountOptions): boolean {
  return options?.isCurrent?.() !== false;
}

/** 视口内加载占位。不阻塞侧栏与页面其他交互。 */
export const VIEWPORT_LOADING_TEXT = "正在加载三维视口…";

/** 动态导入失败时的只读回退。 */
export const VIEWPORT_LOAD_FAILED_TEXT =
  "三维视口没有载入。已保留文字、表格与 SVG 视图可供查阅。";

/** WebGL 不可用时的只读降级。议题要求写明上下文无法创建，并保留文字、表格与 SVG。 */
export const WEBGL_UNAVAILABLE_TEXT =
  "当前环境无法创建 WebGL 渲染上下文。已保留文字、表格与 SVG 视图可供查阅。";

/** 上下文丢失时暂停绘制，文字与表图仍可查阅。 */
export const WEBGL_CONTEXT_LOST_TEXT =
  "WebGL 渲染上下文已丢失。三维视口已暂停。已保留文字、表格与 SVG 视图可供查阅。";

export function treeViewNeedsGltf(view: TreeView): boolean {
  return view === "geometry";
}

export function treeViewNeedsAccess(view: TreeView): boolean {
  return view === "playback";
}

export function hashNeedsThree(hash: string): boolean {
  const view = treeViewFromHash(hash);
  return treeViewNeedsGltf(view) || treeViewNeedsAccess(view);
}

/**
 * 加载代次。begin 开始一次加载；cancel 或下一次 begin 使旧 token 失效。
 * 快速切页后，过期加载不得把旧视口挂到新 DOM。
 */
export interface LoadGate {
  begin(): number;
  cancel(): void;
  current(): number;
  isCurrent(token: number): boolean;
}

export function createLoadGate(): LoadGate {
  let generation = 0;
  return {
    begin() {
      generation += 1;
      return generation;
    },
    cancel() {
      generation += 1;
    },
    current() {
      return generation;
    },
    isCurrent(token: number) {
      return token === generation;
    },
  };
}

export function viewportHost(canvas: HTMLCanvasElement): HTMLElement | null {
  return canvas.parentElement;
}

/** WebGL 降级时收起重置控件，避免留下点了也不工作的按钮。 */
export function setViewportResetAvailable(control: HTMLElement, available: boolean): void {
  control.hidden = !available;
  if (control instanceof HTMLButtonElement) {
    control.disabled = !available;
  }
  for (const button of control.querySelectorAll("button")) {
    button.disabled = !available;
  }
}

export function idleViewportHandle(canvas: HTMLCanvasElement): ViewportHandle {
  return {
    dispose() {
      const host = viewportHost(canvas);
      if (host) clearViewportFallback(host);
    },
  };
}

export function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : "未知错误";
}

export function showViewportFallback(
  host: HTMLElement,
  text: string,
  kind: "loading" | "error",
): void {
  const existing = host.querySelector(".viewport-fallback");
  const note = existing instanceof HTMLElement ? existing : document.createElement("p");
  if (!(existing instanceof HTMLElement)) {
    note.className = "viewport-fallback";
    host.append(note);
  }
  note.dataset.state = kind;
  note.setAttribute("role", kind === "error" ? "alert" : "status");
  note.textContent = text;
  host.dataset.fallback = kind;
}

export function clearViewportFallback(host: HTMLElement): void {
  host.querySelector(".viewport-fallback")?.remove();
  delete host.dataset.fallback;
}

/** 丢掉旧 canvas 上的 WebGL 上下文，换一块同属性的新画布供再次挂载。 */
export function replaceCanvas(canvas: HTMLCanvasElement): HTMLCanvasElement {
  const next = canvas.cloneNode(false);
  if (!(next instanceof HTMLCanvasElement)) return canvas;
  canvas.replaceWith(next);
  return next;
}
