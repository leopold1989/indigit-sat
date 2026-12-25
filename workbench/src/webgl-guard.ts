/**
 * WebGL 可用性探测与上下文丢失状态机。
 * 状态机不碰 DOM，供单元测试覆盖；探测与事件绑定给视口挂载使用。
 */

export type GpuPhase =
  | "idle"
  | "loading"
  | "ready"
  | "load-failed"
  | "webgl-unavailable"
  | "context-lost";

export type GpuEvent =
  | { type: "start-load" }
  | { type: "cancel" }
  | { type: "load-ok" }
  | { type: "load-failed" }
  | { type: "webgl-unavailable" }
  | { type: "context-lost" }
  | { type: "context-restored" };

export function reduceGpuPhase(phase: GpuPhase, event: GpuEvent): GpuPhase {
  switch (event.type) {
    case "start-load":
      return "loading";
    case "cancel":
      return "idle";
    case "load-ok":
      return phase === "loading" ? "ready" : phase;
    case "load-failed":
      return phase === "loading" ? "load-failed" : phase;
    case "webgl-unavailable":
      return "webgl-unavailable";
    case "context-lost":
      return phase === "ready" || phase === "context-lost" ? "context-lost" : phase;
    case "context-restored":
      return phase === "context-lost" ? "ready" : phase;
  }
}

export function probeWebGL(): boolean {
  try {
    const canvas = document.createElement("canvas");
    const gl = canvas.getContext("webgl2") ?? canvas.getContext("webgl");
    if (gl === null) return false;
    const lose = gl.getExtension("WEBGL_lose_context");
    lose?.loseContext();
    return true;
  } catch {
    return false;
  }
}

export interface WebGLContextBinding {
  unbind: () => void;
}

export function bindWebGLContext(
  canvas: HTMLCanvasElement,
  handlers: {
    onLost: () => void;
    onRestored: () => void;
  },
): WebGLContextBinding {
  const onLost = (event: Event): void => {
    event.preventDefault();
    handlers.onLost();
  };
  const onRestored = (): void => {
    handlers.onRestored();
  };
  canvas.addEventListener("webglcontextlost", onLost);
  canvas.addEventListener("webglcontextrestored", onRestored);
  return {
    unbind() {
      canvas.removeEventListener("webglcontextlost", onLost);
      canvas.removeEventListener("webglcontextrestored", onRestored);
    },
  };
}
