import "./styles/screening.css";
import "./styles/catalog.css";
import { draftTools } from "./render-draft.ts";
import type { Draft } from "./draft-storage.ts";
import { h } from "./dom.ts";
import { downloadFixtureFile } from "./download.ts";
import { catalogCard } from "./render-catalog.ts";
import { screeningCard } from "./render-screening.ts";
import { briefButton, liveStatus } from "./render-compare-shared.ts";
import { decodeReview, encodeReview, maxNote, maxReviewBytes, previewLines, type CheckedReview } from "./review.ts";

function jump(id: string): void {
  const section = document.getElementById(id);
  if (!section) return;
  const header = document.querySelector(".top")?.getBoundingClientRect().height ?? 0;
  section.tabIndex = -1;
  section.focus({ preventScroll: true });
  window.scrollBy({ top: section.getBoundingClientRect().top - header - 12, behavior: "instant" });
}

function shortcuts(): HTMLElement {
  const targets = [
    ["catalog", "公开卫星"], ["screening", "可行域筛选"], ["scheme-input-diff", "参数差异"],
    ["batch-compare", "多方案权衡"], ["sweep-preview", "一维扫频"], ["sweep-grid", "二维网格"],
  ] as const;
  const buttons = targets.map(([id, name]) => {
    const button = briefButton(name, "jump-" + id);
    button.addEventListener("click", () => jump(id));
    return button;
  });
  return h("nav", { className: "compare-brief", attrs: { "aria-label": "方案对照页内导航" } }, [
    h("strong", { text: "快速定位" }), ...buttons,
  ]);
}

function back(id: string): HTMLButtonElement {
  const button = briefButton("返回复核记录", id + "-back");
  button.addEventListener("click", () => jump("review"));
  return button;
}

export function reviewTools() {
  const save = briefButton("下载复核文件", "review-save");
  const open = briefButton("打开复核文件", "review-open");
  const file = h("input", { attrs: { type: "file", accept: ".json,application/json", hidden: "" } });
  const note = h("textarea", { attrs: {
    id: "review-note", maxlength: String(maxNote), rows: "3", "aria-label": "复核备注",
    placeholder: "记录比较目的、待确认的问题或复查结论…",
  } });
  const notes = h("details", {}, [h("summary", { text: "复核备注" }), note]);
  const count = h("span");
  const feedback = liveStatus();
  const preview = h("div", { attrs: { id: "review-preview", hidden: "" } });
  const catalog = catalogCard(changed);
  const screening = screeningCard(changed);
  let revision = 0;
  let saving = false;
  let edits = 0;
  let saved = 0;
  const read = () => ({ entries: catalog.read(), ...screening.read(), note: note.value });
  const draft = draftTools({
    read,
    preview: (record) => loadReview(Promise.resolve(record.raw), record),
    cancelPreview: () => { revision++; closePreview(); message(""); },
  });

  function message(text: string, error = false): void {
    feedback.classList.toggle("mark-gap", error);
    feedback.textContent = text;
  }
  function changed(): void {
    if (edits === saved && preview.hidden) message("");
    edits++;
    refresh();
    draft.changed();
  }
  function refresh(): void {
    const snapshots = catalog.read().length;
    const { reports, points } = screening.read();
    const hasContent = Boolean(snapshots || reports.length || note.value.trim());
    count.textContent = snapshots + " 份快照 · " + reports.length + " 份报告" +
      (points.marks.length ? " · 已复核 " + points.marks.filter((m) => m.progress === "reviewed").length + " / " + points.marks.length : "") + (note.value.trim() ? " · 含备注" : "") +
      (hasContent && edits !== saved ? " · 有改动未下载" : "");
    save.disabled = saving || !hasContent;
  }
  function closePreview(): void {
    preview.replaceChildren();
    preview.hidden = true;
  }
  function confirmReview(data: CheckedReview, local?: Draft): void {
    const accept = briefButton(local ? "恢复并续存草稿" : "恢复这份记录", "review-restore");
    const cancel = briefButton("取消", "review-cancel");
    cancel.addEventListener("click", () => {
      closePreview();
      message("已取消，当前记录未更改。");
      open.focus();
    });
    accept.addEventListener("click", () => {
      draft.pause();
      catalog.restore(data.entries);
      screening.restore(data.reports, data.selection, data.points);
      note.value = data.note;
      notes.open = Boolean(data.note);
      saved = local ? edits - 1 : edits;
      if (local) draft.resume(local);
      refresh();
      closePreview();
      message(local ? "已恢复本机草稿，仍可下载复核文件。" : "已恢复文件，自动草稿已关闭。文件来源请另行核对。");
      open.focus();
    });
    preview.replaceChildren(
      h("strong", { text: "恢复将替换当前快照、筛选报告、复核清单与备注" }),
      h("p", { text: local ? "恢复后将继续在本机保存更改。" : "打开文件会停止自动保存，并保留已存的本机草稿。" }),
      ...previewLines(data).map((text) => h("p", { text })),
      h("div", { className: "compare-brief" }, [accept, cancel]),
    );
    preview.hidden = false;
    accept.focus();
  }

  note.addEventListener("input", changed);
  save.addEventListener("click", () => {
    saving = true;
    refresh();
    const version = edits;
    const data = read();
    void encodeReview(data).then((text) => {
      downloadFixtureFile("indigit-sat-review.json", text, "application/json");
      if (edits === version) {
        saved = version;
        message("已下载复核文件。");
      } else {
        message("下载的是点击时的版本，当前记录已更改。");
      }
    }).catch((error: unknown) => {
      message(error instanceof Error ? error.message : "下载失败。", true);
    }).finally(() => { saving = false; refresh(); });
  });
  open.addEventListener("click", () => file.click());
  file.addEventListener("change", () => {
    const one = file.files?.[0];
    file.value = "";
    if (!one) return;
    if (one.size > maxReviewBytes) {
      revision++;
      closePreview();
      message("复核文件超过 10 MiB。", true);
      return;
    }
    loadReview(one.text());
  });
  function loadReview(text: Promise<string>, local?: Draft): void {
    const current = ++revision;
    closePreview();
    message("正在核对本地文件…");
    void text.then(decodeReview).then((data) => {
      if (current !== revision) return;
      message("文件内容与校验值一致，请核对预览。");
      confirmReview(data, local);
    }).catch((error: unknown) => {
      if (current !== revision) return;
      message(error instanceof Error ? error.message : "读取复核文件失败。", true);
    });
  }
  refresh();
  for (const section of [catalog.root, screening.root]) {
    const title = section.querySelector("h2")!;
    section.prepend(h("div", { className: "compare-brief" }, [title, back(section.id)]));
  }
  const toolbar = h("section", { className: "card", attrs: { id: "review", "aria-label": "复核记录" } }, [
    shortcuts(),
    h("div", { className: "compare-brief" }, [
      h("strong", { text: "复核记录" }), count, save, open, file, feedback,
    ]),
    notes,
    h("p", { className: "card-note", text: "复核文件和草稿均包含已保留的卫星快照、完整报告（含未显示的点）、当前分类、复核清单和备注。" }),
    draft.root, preview,
  ]);
  return { toolbar, catalog: catalog.root, screening: screening.root };
}
