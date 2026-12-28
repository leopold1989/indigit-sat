import { axes, coordinates, type Screening } from "./screening.ts";

const labels: Record<string, [string, string]> = {
  altitude_m: ["高度", "m"], ltan_hours: ["LTAN", "h"], battery_capacity_j: ["储能", "J"],
  array_cell_efficiency: ["电池片效率", ""], sunlit_load_w: ["日照负载", "W"], eclipse_load_w: ["地影负载", "W"],
};

export function label(axis: string, value?: string): string {
  const [name, unit] = labels[axis] ?? [axis, ""];
  return [name, value, unit].filter(Boolean).join(" ");
}

export function shown(value: string): string {
  return value === "missing" ? "缺失" : value.replace(/\.0+$/, "");
}

export function pointTitle(data: Screening, index: number): string {
  const names = axes(data);
  const coords = coordinates(data.rows[index]!).map((value, i) => label(names[i]!, shown(value)));
  return ["序号 " + index, ...coords].join(" · ");
}

/** 保留发表坐标，方向键只沿同行或同列寻找当前分类中的下一个点。 */
export function movePoint(key: string, from: number, columns: number, visible: number[]): number | undefined {
  if (key === "Home") return visible[0];
  if (key === "End") return visible.at(-1);
  const step = key === "ArrowLeft" ? -1 : key === "ArrowRight" ? 1 :
    key === "ArrowUp" ? -columns : key === "ArrowDown" ? columns : 0;
  if (!step) return undefined;
  const horizontal = key === "ArrowLeft" || key === "ArrowRight";
  for (let i = from + step; i >= 0 && i <= (visible.at(-1) ?? -1); i += step) {
    if (horizontal && Math.floor(i / columns) !== Math.floor(from / columns)) break;
    if (visible.includes(i)) return i;
  }
  return from;
}
