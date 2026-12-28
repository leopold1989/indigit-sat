import type { CatalogEntry } from "./catalog.ts";
import { relation, snapshotCsv, snapshotRows } from "./catalog-compare.ts";
import { h } from "./dom.ts";
import { bindDownload, briefButton, liveStatus } from "./render-compare-shared.ts";

function comparison(a: CatalogEntry, b: CatalogEntry): HTMLElement {
  const header = h("tr", {}, ["字段", "A · " + a.record.id, "B · " + b.record.id].map((text) =>
    h("th", { text, attrs: { scope: "col" } })));
  const rows = snapshotRows(a, b).map(([field, ...values]) =>
    h("tr", {}, [
      h("th", { text: field, attrs: { scope: "row" } }),
      ...values.map((value) => h("td", { text: value || "缺失" })),
    ]));
  return h("div", { className: "sheet-scroll", attrs: { tabindex: "0", role: "region", "aria-label": "已保留的卫星快照" } }, [
    h("table", { className: "gp-pair", attrs: { "aria-label": "公开卫星快照对照" } }, [
      h("thead", {}, [header]), h("tbody", {}, rows),
    ]),
  ]);
}

export function snapshotTray(changed: () => void) {
  const host = h("div", { attrs: { id: "catalog-snapshots", hidden: "" } });
  const status = liveStatus();
  let pinned: CatalogEntry[] = [];

  function display(entries: CatalogEntry[]): void {
    pinned = entries;
    host.replaceChildren();
    host.hidden = !pinned.length;
    const [a, b] = pinned;
    if (!a) return;
    const buttons: HTMLElement[] = [];
    const panel = h("div", { className: "gp-record" }, [
      h("h3", { text: "已保留的快照 · " + entries.length + " / 2" }),
    ]);
    if (b) {
      const swap = briefButton("交换 A/B", "catalog-swap");
      swap.addEventListener("click", () => {
        display([b, a]);
        changed();
        host.querySelector("button")?.focus({ preventScroll: true });
      });
      const csv = briefButton("下载对照 CSV", "catalog-pair-csv");
      bindDownload(csv, status, "gp-" + a.record.id + "-" + b.record.id + ".csv", () => snapshotCsv(a, b), "text/csv");
      buttons.push(swap, csv);
      panel.append(h("p", { className: "screen-rules", text: relation(a, b) }), comparison(a, b));
    } else {
      panel.append(h("p", { text: "A · " + (a.record.name || a.record.id) + " · NORAD " + a.record.id + " · " + a.record.epoch }),
        h("p", { className: "card-note", text: a.source + "。再保留一份快照即可并排查阅。" }));
    }
    entries.forEach((entry, i) => {
      const side = i === 0 ? "A" : "B";
      const file = briefButton("下载 " + side + " 原文", "catalog-file-" + side);
      bindDownload(file, status, "gp-" + side + "-" + entry.record.id + ".csv", () => entry.raw, "text/csv");
      const remove = briefButton("移除 " + side, "catalog-remove-" + side);
      remove.addEventListener("click", () => {
        display(entries.filter((point) => point !== entry));
        changed();
        const focus = host.querySelector("button") ?? document.querySelector<HTMLButtonElement>("#catalog-pin:not(:disabled), #catalog-open");
        focus?.focus({ preventScroll: true });
      });
      buttons.push(file, remove);
    });
    status.textContent = "";
    panel.append(h("div", { className: "compare-brief" }, [...buttons, status]),
      h("p", { className: "card-note", text: "公开估计值 · TEME · SGP4 · unverified。快照只留在本页，下载复核文件可供下次恢复。" }));
    host.append(panel);
  }
  return { host, display, read: () => pinned };
}
