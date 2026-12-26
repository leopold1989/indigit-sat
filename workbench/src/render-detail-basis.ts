import { tableScroll } from "./ui/table-scroll.ts";
import { h } from "./dom.ts";
import type { EvidenceRow, ProvenanceItem, ScreenFixture } from "./types.ts";

/** `#evidence` 与 `#provenance`：只列出已登记来源和证据。不确定度缺失保持缺失。 */

export function buildEvidenceSection(evidence: EvidenceRow[]): HTMLElement {
  return h("section", { className: "card card-span-3", attrs: { id: "evidence" } }, [
    h("h2", { text: "证据" }),
    h("p", { className: "info", text: "全部已登记行在表里。科学状态在核对完成前是未验证。" }),
    h("details", { className: "card-fold", attrs: { "data-fold": "evidence" } }, [
      h("summary", { text: "证据表" }),
      tableScroll("证据表，可横向滚动", [
        h("table", {}, [
          h("caption", { text: "数据项、来源、标记和科学状态。" }),
          h("thead", {}, [
            h("tr", {}, [
              h("th", { text: "数据项", attrs: { scope: "col" } }),
              h("th", { text: "来源", attrs: { scope: "col" } }),
              h("th", { text: "标记", attrs: { scope: "col" } }),
              h("th", { text: "科学状态", attrs: { scope: "col" } }),
            ]),
          ]),
          h(
            "tbody",
            {},
            evidence.map((row) =>
              h("tr", {}, [
                h("th", { text: row.item, attrs: { scope: "row" } }),
                h("td", { text: row.source }),
                h("td", { text: row.mark }),
                h("td", { text: row.status }),
              ]),
            ),
          ),
        ]),
      ]),
    ]),
  ]);
}

export function buildProvenanceSection(fixture: ScreenFixture, provenance: ProvenanceItem[]): {
  provenanceSection: HTMLElement;
  provenanceExportHost: HTMLElement;
} {
  const provenanceExportHost = h("div", { className: "provenance-export-host", attrs: { id: "provenance-export" } });
  const provenanceSection = h("section", { className: "card card-span-3", attrs: { id: "provenance" } }, [
    h("div", { className: "panel-title" }, [h("h2", { text: "来源" }), h("span", { className: "tag", text: "只读" })]),
    h("p", { className: "info", text: "全部已登记输入在列表里。不确定度没有字段，记为缺失。" }),
    provenanceExportHost,
    h("details", { className: "card-fold", attrs: { "data-fold": "provenance" } }, [
      h("summary", { text: "已登记来源" }),
      h(
        "div",
        { className: "prov-list" },
        provenance.map((item) => provenanceCard(item)),
      ),
    ]),
    h("details", { className: "card-fold" }, [
      h("summary", { text: "方案 JSON 原文" }),
      h("pre", { text: fixture.scheme_a_text }),
      h("pre", { text: fixture.scheme_b_text }),
    ]),
  ]);
  return { provenanceSection, provenanceExportHost };
}

function provenanceCard(item: ProvenanceItem): HTMLElement {
  return h("article", { className: "prov-item" }, [
    h("h3", { text: item.label }),
    h("p", { className: "prov-value", text: item.valueText }),
    definition("方案", item.scheme),
    definition("来源类别", item.source),
    definition("单位", item.unit),
    definition("参考系或作用点", item.frame),
    definition("适用域", item.domain),
    definition("不确定度", item.uncertainty),
    definition("登记或原始来源", item.origin),
    definition("冻结配置身份", item.frozenIdentity),
    definition("冻结状态", item.frozenState),
  ]);
}

function definition(term: string, value: string): HTMLElement {
  return h("p", { className: "def" }, [h("span", { text: term }), h("span", { text: value })]);
}
