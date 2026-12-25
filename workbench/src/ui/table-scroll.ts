import { h } from "../dom.ts";

/** 多列表格横向滚动容器的共用类名。打印样式按这个类展开裁切。 */
export const TABLE_SCROLL_CLASS = "sheet-scroll";

export const TABLE_SCROLL_FALLBACK_LABEL = "数据表，可横向滚动";

/** 空标签退回通用中文名称，避免滚动区域没有可访问名称。 */
export function tableScrollLabel(label: string): string {
  const trimmed = label.trim();
  return trimmed.length === 0 ? TABLE_SCROLL_FALLBACK_LABEL : trimmed;
}

/** 横向滚动区域的无障碍属性。键盘聚焦后可用方向键滚动。 */
export function tableScrollAttrs(label: string): Record<string, string> {
  return {
    role: "region",
    tabindex: "0",
    "aria-label": tableScrollLabel(label),
  };
}

/** 把已经画好的表放进可聚焦的横向滚动容器。不改表内数字。 */
export function tableScroll(label: string, children: Node[] = []): HTMLElement {
  return h("div", { className: TABLE_SCROLL_CLASS, attrs: tableScrollAttrs(label) }, children);
}
