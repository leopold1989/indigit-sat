import { h } from "./dom.ts";
import { DraftConflict, draftStorage, type Draft } from "./draft-storage.ts";
import { briefButton, liveStatus } from "./render-compare-shared.ts";
import { encodeReview, maxReviewBytes, type Review } from "./review.ts";

interface DraftHost {
  read: () => Review;
  preview: (draft: Draft) => void;
  cancelPreview: () => void;
}

export function draftTools(host: DraftHost) {
  const toggle = briefButton("开启本机自动草稿", "draft-toggle");
  const open = briefButton("预览草稿", "draft-open");
  const clear = briefButton("删除草稿", "draft-clear");
  const remove = briefButton("确认删除", "draft-remove");
  const keep = briefButton("取消", "draft-keep");
  const label = h("span");
  const status = liveStatus();
  const confirm = h("div", { className: "compare-brief", attrs: { hidden: "" } }, [
    h("span", { text: "仅删除此浏览器的草稿，当前页面保持不变。" }), keep, remove,
  ]);
  let stored: Draft | null = null;
  let enabled = false;
  let ready = false;
  let busy = false;
  let version = 0;
  let timer: number | undefined;
  let writes = Promise.resolve();

  function controls(): void {
    toggle.hidden = Boolean(stored && !enabled);
    toggle.disabled = !ready || busy;
    const text = enabled ? "关闭自动草稿" : "开启本机自动草稿";
    toggle.textContent = text;
    toggle.setAttribute("aria-label", text);
    open.hidden = clear.hidden = enabled || !stored || !confirm.hidden;
    open.disabled = clear.disabled = busy;
    label.textContent = stored ? "本机草稿 · " + new Date(stored.time).toLocaleString("zh-CN", { hour12: false }) : "";
  }

  function message(text: string, error = false): void {
    status.classList.toggle("mark-gap", error);
    status.textContent = text;
  }

  function pause(): void {
    version++;
    window.clearTimeout(timer);
    confirm.hidden = true;
    if (enabled) message("已停止自动保存。");
    enabled = false;
    controls();
  }

  function fail(error: unknown): void {
    pause();
    if (error instanceof DraftConflict) {
      stored = error.latest;
      message(error.message, true);
    } else {
      message("本机草稿不可用，请检查浏览器存储权限和空间，先手动下载复核文件。", true);
    }
    controls();
  }

  async function save(current: number): Promise<void> {
    if (!enabled || version !== current) return;
    const data = host.read();
    if (!data.entries.length && !data.reports.length && !data.note.trim()) {
      message(stored ? "页面为空，保留上次草稿。" : "已开启，有内容时自动保存。");
      return;
    }
    const raw = await encodeReview(data);
    if (!enabled || version !== current) return;
    if (new TextEncoder().encode(raw).length > maxReviewBytes) throw new Error("草稿过大。");
    busy = true;
    controls();
    try {
      stored = await draftStorage({
        expected: stored?.id ?? null,
        next: { id: crypto.randomUUID(), time: Date.now(), raw },
      });
      if (enabled && version === current) message("已自动保存到本机。");
    } finally {
      busy = false;
      controls();
    }
  }

  function changed(): void {
    if (!enabled) return;
    const current = ++version;
    window.clearTimeout(timer);
    message("正在保存草稿…");
    timer = window.setTimeout(() => {
      writes = writes.then(() => save(current)).catch(fail);
    }, 350);
  }

  async function access(action: "initial" | "preview" | "delete"): Promise<void> {
    const current = version;
    const deleting = action === "delete";
    busy = true;
    controls();
    try {
      if (!globalThis.crypto?.subtle) throw new Error("需要安全上下文");
      stored = await draftStorage(deleting ? { expected: stored!.id, next: null } : undefined);
      ready = true;
      if (deleting) message("已删除本机草稿。");
      else if (action === "preview" && current === version) {
        if (stored) {
          message("请核对下方预览。");
          host.preview(stored);
        } else message("草稿已在其他窗口删除。");
      } else if (stored) message("发现可恢复的记录，请先预览。");
    } catch (error) {
      fail(error);
    } finally {
      busy = false;
      controls();
    }
  }
  toggle.addEventListener("click", () => {
    if (enabled) {
      pause();
      return;
    }
    enabled = true;
    controls();
    changed();
  });
  open.addEventListener("click", () => {
    host.cancelPreview();
    void access("preview");
  });
  clear.addEventListener("click", () => {
    host.cancelPreview();
    confirm.hidden = false;
    controls();
    keep.focus();
  });
  keep.addEventListener("click", () => {
    confirm.hidden = true;
    controls();
    open.focus();
  });
  remove.addEventListener("click", () => {
    confirm.hidden = true;
    void access("delete");
  });

  function resume(draft: Draft): void {
    stored = draft;
    enabled = true;
    controls();
    message("已恢复，后续更改将自动保存到本机。");
  }
  const root = h("div", { className: "draft-bar", attrs: { id: "review-draft" } }, [
    h("div", { className: "compare-brief" }, [toggle, label, open, clear, status]), confirm,
    h("p", { className: "card-note", text: "默认关闭。开启后在此浏览器和网址下明文保留一份草稿。换设备前请下载，公用设备使用后请删除。" }),
  ]);
  void access("initial");
  return { root, changed, pause, resume };
}
