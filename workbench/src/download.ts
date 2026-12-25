/** 把已经加载的原文下载成文件。不改写正文，不调用 sat。 */
export function downloadFixtureFile(
  filename: string,
  body: string,
  mediaType: "text/plain" | "application/json" | "text/markdown" | "text/csv",
): void {
  const blob = new Blob([body], { type: mediaType });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  link.tabIndex = -1;
  const returnFocus = document.activeElement;
  document.body.append(link);
  link.click();
  link.remove();
  if (returnFocus instanceof HTMLElement) returnFocus.focus();
  window.setTimeout(() => {
    URL.revokeObjectURL(url);
  }, 1000);
}
