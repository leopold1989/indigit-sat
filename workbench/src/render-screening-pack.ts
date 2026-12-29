import { h } from "./dom.ts";
import { briefButton, liveStatus } from "./render-compare-shared.ts";
import { readScreeningPack, type PackReport, type ScreeningPack } from "./screening-pack.ts";
import { label } from "./screening-map.ts";
import { axes, ruleText } from "./screening.ts";

type OpenReports = (texts: string[]) => void;

function comparisonGroup(group: PackReport[], index: number, open: OpenReports): HTMLElement {
  const { data } = group[0]!;
  const title = axes(data).map((axis) => label(axis)).join(" × ") + " · " + data.rows.length + " 个点";
  const actions = h("div", { className: "compare-brief" });
  if (group.length > 1) {
    const compare = briefButton("并排对照", "pack-compare-" + index, "并排对照 " + title);
    const choices = ["A", "B"].map((side, i) => {
      const field = h("select", { attrs: { "aria-label": title + " · 报告 " + side } },
        group.map(({ name }) => h("option", { text: name })));
      field.selectedIndex = i;
      field.addEventListener("change", () => { compare.disabled = choices[0]!.selectedIndex === choices[1]!.selectedIndex; });
      actions.append(h("label", {}, [document.createTextNode(side + " "), field]));
      return field;
    });
    compare.addEventListener("click", () => open(choices.map((choice) => group[choice.selectedIndex]!.raw)));
    actions.append(compare);
  }
  const singles = group.map(({ name, raw }, i) => {
    const button = briefButton(name, "pack-open-" + index + "-" + i);
    button.addEventListener("click", () => open([raw]));
    return button;
  });
  return h("div", { className: "pack-group" }, [
    h("strong", { text: title }), h("p", { className: "card-note", text: ruleText(data) }),
    actions, h("div", { className: "compare-brief" }, [h("span", { text: "单独查看" }), ...singles]),
  ]);
}

export function packBrowser(open: OpenReports) {
  const folder = briefButton("打开资料包", "pack-folder");
  const multiple = briefButton("多选整包文件", "pack-files");
  const status = liveStatus();
  const close = briefButton("关闭资料包", "pack-close");
  const results = h("div", { attrs: { id: "pack-results", hidden: "" } });
  let revision = 0;
  function show(pack: ScreeningPack): void {
    const n = pack.groups.reduce((total, group) => total + group.length, 0);
    results.replaceChildren(
      h("div", { className: "compare-brief" }, [
        h("strong", { text: pack.title }), close,
      ]),
      h("p", { text: "已按清单核对 " + pack.count + " 份产物 · " + n + " 份筛选报告 · " + pack.groups.length + " 组" }),
      h("p", { className: "card-note", text: n
        ? "每组模型、约束和采样坐标一致。选择一份报告查看，或在组内对照不同报告。请另行确认清单来源。"
        : "该包没有带筛选条件的报告。可用带 limits 的清单生成筛选资料包。" }),
      ...pack.groups.map((group, i) => comparisonGroup(group, i, open)),
    );
    results.hidden = false;
  }
  async function load(files: File[]): Promise<void> {
    const current = ++revision;
    status.classList.remove("mark-gap");
    status.textContent = "正在本地核对资料包…";
    try {
      const pack = await readScreeningPack(files);
      if (current !== revision) return;
      show(pack);
      status.textContent = "字节数、SHA-256 与清单一致。";
    } catch (error) {
      if (current !== revision) return;
      status.classList.add("mark-gap");
      status.textContent = (error instanceof Error ? error.message : "无法读取资料包。") + " 原数据未变。";
    }
  }
  // 目录选择可能异步完成，控件与面板同寿命，读取后清空以便重新选择同一包。
  function picker(button: HTMLButtonElement, directory: boolean): HTMLInputElement {
    const input = h("input", { attrs: { type: "file", multiple: "", hidden: "" } });
    if (directory) input.setAttribute("webkitdirectory", "");
    input.addEventListener("change", () => {
      const files = Array.from(input.files ?? []);
      input.value = "";
      if (files.length) void load(files);
    });
    button.addEventListener("click", () => input.click());
    return input;
  }
  close.addEventListener("click", () => {
    revision++;
    results.replaceChildren();
    results.hidden = true;
    status.textContent = "已关闭资料包，当前报告不变。";
    folder.focus();
  });
  return h("details", { className: "pack-browser", attrs: { id: "pack-browser" } }, [
    h("summary", { text: "从资料包选择报告" }),
    h("p", { className: "card-note", text: "选择 trade-pack 文件夹，或多选其中所有文件（含 manifest.json）。仅在本机读取，不上传。" }),
    h("div", { className: "compare-brief" }, [folder, multiple, status]),
    picker(folder, true), picker(multiple, false), results,
  ]);
}
