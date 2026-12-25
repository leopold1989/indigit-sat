/** 方案几何视口的 DOM 挂点。不含 Three.js，主入口可以静态引用。 */
export interface GltfMount {
  canvas: HTMLCanvasElement;
  viewport: HTMLElement;
  status: HTMLElement;
  legend: HTMLElement;
  reset: HTMLButtonElement;
  resetStatus: HTMLElement;
  url: string;
  title: HTMLElement;
  nodes: HTMLElement;
  prefixNote: HTMLElement;
  requestedSchemeId: string;
}
