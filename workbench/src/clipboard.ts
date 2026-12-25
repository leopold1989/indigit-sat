export type CopyResult = { ok: true } | { ok: false; reason: string };

/** 把已经格式化的文本写入剪贴板。剪贴板不可用时走选区复制，再不行就返回失败。 */
export async function copyText(text: string): Promise<CopyResult> {
  if (typeof navigator !== "undefined" && navigator.clipboard !== undefined && typeof navigator.clipboard.writeText === "function") {
    try {
      await navigator.clipboard.writeText(text);
      return { ok: true };
    } catch {
      // 继续走选区复制。
    }
  }
  if (fallbackCopy(text)) return { ok: true };
  return { ok: false, reason: "复制失败：剪贴板不可用" };
}

function fallbackCopy(text: string): boolean {
  if (typeof document === "undefined") return false;
  const area = document.createElement("textarea");
  area.value = text;
  area.setAttribute("readonly", "");
  area.setAttribute("aria-hidden", "true");
  area.style.position = "fixed";
  area.style.left = "-9999px";
  document.body.append(area);
  area.select();
  let copied = false;
  try {
    copied = document.execCommand("copy");
  } catch {
    // 选区复制失败时保持 false。
  }
  area.remove();
  return copied;
}

export function applyCopyStatus(status: HTMLElement, result: CopyResult, okText: string): void {
  status.textContent = result.ok ? okText : result.reason;
  status.classList.toggle("mark-gap", !result.ok);
}

export function bindCopyButton(
  button: HTMLElement,
  status: HTMLElement,
  readText: () => string,
  okText = "已复制",
): void {
  button.addEventListener("click", () => {
    void copyText(readText()).then((result) => {
      applyCopyStatus(status, result, okText);
    });
  });
}

