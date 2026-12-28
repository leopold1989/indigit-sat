import { h } from "./dom.ts";
import { epochAge, elementFields } from "./catalog-compare.ts";
import { snapshotTray } from "./render-catalog-pair.ts";
import { catalogSamples, maxCatalogBytes, readGP, type CatalogEntry } from "./catalog.ts";
import { catalogSample, queryGP } from "./catalog-query.ts";
import { bindDownload, briefButton, liveStatus } from "./render-compare-shared.ts";

function details({ record, source, hash, raw }: CatalogEntry, pin: HTMLButtonElement): HTMLElement {
  const status = liveStatus();
  const csv = briefButton("下载原始 CSV", "catalog-download");
  bindDownload(csv, status, "gp-catnr-" + record.id + ".csv", () => raw, "text/csv");
  return h("div", { className: "gp-record" }, [
    h("h3", { text: (record.name || "名称缺失") + " · NORAD " + record.id }),
    h("p", { text: "国际编号 " + (record.objectID || "缺失") + " · 历元 " + record.epoch }),
    h("dl", { className: "gp-elements" }, elementFields.map((text, i) => h("div", {}, [
      h("dt", { text }), h("dd", { className: "num", text: record.values[i] }),
    ]))),
    h("p", { className: "card-note", text: source + " · " + epochAge(record.epoch, Date.now()) }),
    h("p", { className: "card-note", text: "地球 · TEME · UTC · SGP4 平均根数 · 估计值 · unverified。仅供查阅，不预测当前位置，不写入仿真方案。" }),
    h("div", { className: "compare-brief" }, [
      pin, csv, h("details", {}, [h("summary", { text: "文件 SHA-256" }), h("p", { text: hash })]), status,
    ]),
  ]);
}

export function catalogCard(changed: () => void) {
  const input = h("input", { attrs: {
    id: "catalog-norad", type: "text", inputmode: "numeric", autocomplete: "off", placeholder: "例如 39084",
  } });
  const submit = briefButton("在线查询", "catalog-query");
  submit.type = "submit";
  const form = h("form", { className: "compare-brief" }, [
    h("label", { text: "NORAD 编号", attrs: { for: input.id } }), input, submit,
  ]);
  const feedback = liveStatus();
  const host = h("div", { attrs: { id: "catalog-results", hidden: "" } });
  let revision = 0;
  let currentEntry: CatalogEntry | undefined;
  const pin = briefButton("保留到对照", "catalog-pin");
  const tray = snapshotTray(() => { syncPin(); changed(); });

  function syncPin(): void {
    const saved = tray.read();
    const already = saved.some((entry) => entry.raw === currentEntry?.raw);
    pin.disabled = already || saved.length === 2;
    pin.textContent = already ? "此快照已保留" : saved.length === 2 ? "已满，请先移除一份" : "保留到对照";
    pin.setAttribute("aria-label", pin.textContent);
  }
  pin.addEventListener("click", () => {
    if (!currentEntry || pin.disabled) return;
    tray.display([...tray.read(), currentEntry]);
    syncPin();
    changed();
    feedback.textContent = "已保留 " + tray.read().length + " 份快照";
    if (tray.read().length === 2) tray.host.querySelector<HTMLElement>(".sheet-scroll")?.focus();
    else input.focus({ preventScroll: true });
  });
  function restore(entries: CatalogEntry[]): void {
    revision++;
    input.value = "";
    currentEntry = entries.length === 1 ? entries[0] : undefined;
    host.replaceChildren();
    host.hidden = !currentEntry;
    if (currentEntry) host.append(details(currentEntry, pin));
    feedback.textContent = "";
    feedback.classList.remove("mark-gap");
    tray.display(entries);
    syncPin();
  }
  async function load(read: () => Promise<CatalogEntry>, online = false): Promise<void> {
    const current = ++revision;
    currentEntry = undefined;
    host.replaceChildren();
    host.hidden = true;
    feedback.classList.remove("mark-gap");
    feedback.textContent = online ? "正在查询公开目录…" : "正在读取快照…";
    try {
      const entry = await read();
      if (current !== revision) return;
      currentEntry = entry;
      syncPin();
      host.replaceChildren(details(entry, pin));
      host.hidden = false;
      feedback.textContent = "已读取 NORAD " + entry.record.id;
    } catch (error) {
      if (current !== revision) return;
      feedback.classList.add("mark-gap");
      const message = error instanceof Error ? error.message : "无法读取快照";
      feedback.textContent = online ? message + " 可改用离线示例或本地 CSV。" : message;
    }
  }
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    if (submit.disabled) return;
    const id = input.value.trim();
    submit.disabled = true;
    void load(() => queryGP(id), true).finally(() => { submit.disabled = false; });
  });
  const demos = catalogSamples.map(([id, name, ref, pin]) => {
    const button = briefButton(name + " · " + id, "catalog-" + id);
    button.addEventListener("click", () => { void load(() => catalogSample(id, ref, pin)); });
    return button;
  });
  const file = h("input", { attrs: { type: "file", accept: ".csv,text/csv", hidden: "" } });
  const open = briefButton("打开本地 CSV", "catalog-open");
  open.addEventListener("click", () => file.click());
  file.addEventListener("change", () => {
    const one = file.files?.[0];
    file.value = "";
    if (!one) return;
    void load(async () => {
      if (one.size > maxCatalogBytes) throw new Error("单星 CSV 超过 16 KiB");
      return readGP(await one.arrayBuffer(), "本地 CSV · 来源未认证");
    });
  });
  const root = h("section", { className: "card card-span-6 gp-catalog", attrs: { id: "catalog", "aria-labelledby": "catalog-title" } }, [
    h("h2", { text: "公开卫星", attrs: { id: "catalog-title" } }),
    h("p", { className: "card-note", text: "查看公开轨道记录。仅在线查询会向 CelesTrak 发送编号，同一编号两小时内复用缓存。请以记录的 UTC 历元为准。" }),
    form, h("div", { className: "compare-brief" }, [h("span", { text: "离线快照" }), ...demos, open, file, feedback]), host, tray.host,
  ]);
  return { root, restore, read: tray.read };
}
