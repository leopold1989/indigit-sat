import { isRecord } from "./json.ts";

export interface Draft {
  id: string;
  time: number;
  raw: string;
}

export class DraftConflict extends Error {
  readonly latest: Draft | null;
  constructor(latest: Draft | null) {
    super("另一窗口已更新或删除草稿。已停止自动保存，请先下载当前记录。");
    this.latest = latest;
  }
}

const storeName = "drafts";
const slot = "current";

function openDatabase(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open("indigit-sat-review", 1);
    request.onupgradeneeded = () => request.result.createObjectStore(storeName);
    request.onerror = () => reject(request.error);
    request.onblocked = () => reject(new Error("草稿库正在被其他窗口使用。"));
    request.onsuccess = () => resolve(request.result);
  });
}

/** expected 未传时仅查看，null 表示预期没有旧草稿。 */
export function readDraft(value: unknown, expected?: string | null): Draft | null {
  const draft = value === undefined ? null : parseRecord(value);
  if (expected !== undefined && (draft?.id ?? null) !== expected) throw new DraftConflict(draft);
  return draft;
}

function parseRecord(value: unknown): Draft {
  if (!isRecord(value) || typeof value.id !== "string" || !value.id || typeof value.time !== "number" ||
      !Number.isFinite(value.time) || typeof value.raw !== "string") throw new Error("草稿存储格式无效。");
  return { id: value.id, time: value.time, raw: value.raw };
}

interface Edit {
  expected: string | null;
  next: Draft | null;
}

/** 在同一读写事务中核对版本并写入或删除。事务提交后才向界面报告成功。 */
export async function draftStorage(edit?: Edit): Promise<Draft | null> {
  const db = await openDatabase();
  try {
    return await new Promise<Draft | null>((resolve, reject) => {
      const tx = db.transaction(storeName, edit ? "readwrite" : "readonly");
      const store = tx.objectStore(storeName);
      let result: Draft | null = null;
      let failure: unknown;
      tx.oncomplete = () => resolve(result);
      tx.onabort = () => reject(failure ?? tx.error ?? new Error("草稿存储中断。"));
      const read = store.get(slot);
      read.onsuccess = () => {
        try {
          result = readDraft(read.result, edit?.expected);
          if (!edit) return;
          if (edit.next) store.put(edit.next, slot);
          else store.delete(slot);
          result = edit.next;
        } catch (error) {
          failure = error;
          tx.abort();
        }
      };
    });
  } finally {
    db.close();
  }
}
