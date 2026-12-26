import { h } from "../dom.ts";
import type { ShortcutBinding } from "./shortcut-keys.ts";

/**
 * 已用 rg 核对的 keydown 监听：
 * render.ts 树导航与一维扫频逐点聚焦、render-audit.ts 因素/工况与检索、
 * access-view.ts 成像播放步进、本文件的 ? / Escape。
 * 三维视口聚焦时按 R 重置默认视角，写入本表。输入框内不触发。
 */
export const SHORTCUT_BINDINGS: readonly ShortcutBinding[] = [
  { keys: "?", label: "打开或关闭快捷键帮助", scope: "焦点不在输入框、文本框、下拉框或可编辑区域里，且未按 Ctrl / Meta / Alt", group: "通用" },
  { keys: "Escape", label: "关闭快捷键帮助，并把焦点归还顶栏按钮", scope: "帮助面板打开时", group: "通用" },
  { keys: "Escape", label: "返回上一层", scope: "不在根层，且焦点不在输入框里", group: "视图切换" },
  { keys: "Escape", label: "清空「只改一项」检索词", scope: "焦点在 #factors 的关键词输入框里，且检索词不是空的", group: "视图切换" },
  { keys: "Enter", label: "聚焦第一条命中的只改一项", scope: "焦点在 #factors 的关键词输入框里，且当前筛选有命中", group: "视图切换" },
  { keys: "Enter", label: "打开焦点所在的树节点", scope: "路径、根卡，以及带「打开」的卡片", group: "视图切换" },
  { keys: "Space", label: "打开焦点所在的树节点", scope: "路径、根卡，以及带「打开」的卡片", group: "视图切换" },
  { keys: "← → ↑ ↓", label: "在当前这一组标签里切换", scope: "焦点在「只改一项」或「命名工况」里", group: "视图切换" },
  { keys: "Home", label: "切到这一组的第一项", scope: "焦点在「只改一项」或「命名工况」里", group: "视图切换" },
  { keys: "End", label: "切到这一组的最后一项", scope: "焦点在「只改一项」或「命名工况」里", group: "视图切换" },
  { keys: "← →", label: "切换一维扫频已发表工况点", scope: "焦点在 #compare 的扫频趋势图或扫频表行上", group: "视图切换" },
  { keys: "Home", label: "选中一维扫频第一个已发表工况点", scope: "焦点在 #compare 的扫频趋势图或扫频表行上", group: "视图切换" },
  { keys: "End", label: "选中一维扫频最后一个已发表工况点", scope: "焦点在 #compare 的扫频趋势图或扫频表行上", group: "视图切换" },
  { keys: "Escape", label: "清除一维扫频选中工况点", scope: "焦点在 #compare 的参数扫频预览里，且已有选中点", group: "视图切换" },
  { keys: "Space", label: "播放或暂停成像过境", scope: "焦点在 #access 的播放控制或视口里，且不在按钮或输入框上", group: "3D / 时间轴" },
  { keys: "← →", label: "按已发表样本前后各走一步", scope: "焦点在 #access 的播放控制或视口里", group: "3D / 时间轴" },
  { keys: "R", label: "重置默认视角", scope: "焦点在方案几何或成像过境的三维视口容器里，且不在输入框、文本框或快捷键帮助打开时", group: "3D / 时间轴" },
];

export function groupedRows(): HTMLElement[] {
  const groups: Array<ShortcutBinding["group"]> = ["通用", "视图切换", "3D / 时间轴"];
  return groups.map((group) => {
    const items = SHORTCUT_BINDINGS.filter((binding) => binding.group === group).map((binding) =>
      h("li", { className: "shortcut-row" }, [
        h("span", { className: "shortcut-keys", text: binding.keys }),
        h("span", { className: "shortcut-label", text: binding.label }),
        h("span", { className: "shortcut-scope", text: binding.scope }),
      ]),
    );
    return h("section", { className: "shortcut-group" }, [
      h("h3", { className: "shortcut-group-title", text: group }),
      h("ul", { className: "shortcut-list" }, items),
    ]);
  });
}
