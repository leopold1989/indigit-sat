import { h } from "./dom.ts";
import { FIRST_PAINT_STEPS } from "./load-fixture.ts";
import type { TreeView } from "./tree.ts";

export function treeViewNeedsGltf(view: TreeView): boolean {
  return view === "geometry";
}

export function treeViewNeedsAccess(view: TreeView): boolean {
  return view === "playback";
}

/** 首屏六份夹具的确定进度。份数来自已经完成的读取，不是计时。 */
export function mountFirstPaintProgress(root: HTMLElement): (done: number, total: number) => void {
  const boot = root.querySelector(".boot");
  if (!(boot instanceof HTMLElement)) return () => undefined;
  const meter = h("progress", {
    className: "boot-progress",
    attrs: {
      max: String(FIRST_PAINT_STEPS),
      value: "0",
      "aria-label": "首屏夹具已读完的份数",
    },
  });
  const count = h("p", { className: "boot-count", text: `0/${String(FIRST_PAINT_STEPS)}` });
  boot.append(meter, count);
  return (done, total) => {
    meter.max = total;
    meter.value = done;
    count.textContent = `${String(done)}/${String(total)}`;
    meter.setAttribute("aria-valuetext", `已读完 ${String(done)} / ${String(total)} 份`);
  };
}

/** 六份都读完后才改口。进度仍是已完成份数，不按时间填充。 */
export function markFirstPaintDrawn(root: HTMLElement): void {
  const boot = root.querySelector(".boot");
  if (!(boot instanceof HTMLElement)) return;
  const label = boot.querySelector(".boot-label");
  if (label instanceof HTMLElement) label.textContent = "首屏夹具已读完，正在绘制工作台…";
}

export function paintFrame(): Promise<void> {
  return new Promise((resolve) => {
    requestAnimationFrame(() => resolve());
  });
}
