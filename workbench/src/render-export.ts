import {
  currentNavHref,
  exportControlName,
  exportControlText,
  exportFile,
  exportViewFromHash,
} from "./export-view.ts";
import type { LoadedExportText } from "./export-view.ts";
import { treeViewNeedsDetailViews } from "./render-placeholders.ts";
import { treeViewFromHash } from "./tree.ts";
import { hashRouteId } from "./ui/hash-route.ts";

export function openFold(hash: string): void {
  const id = hashRouteId(hash);
  if (id !== "temperature" && id !== "eclipse-energy" && id !== "evidence" && id !== "provenance") return;
  const fold = document.querySelector(`details[data-fold="${id}"]`);
  if (fold instanceof HTMLDetailsElement) fold.open = true;
}

export function createExportSync(options: {
  exportButton: HTMLButtonElement;
  exportStatus: HTMLElement;
  loaded: LoadedExportText;
  workspace: HTMLElement;
  ensureDetailViews: () => Promise<void>;
}): (hash: string) => void {
  const { exportButton, exportStatus, loaded, workspace, ensureDetailViews } = options;
  return (hash: string): void => {
    const view = exportViewFromHash(hash);
    const file = exportFile(view, loaded);
    exportButton.textContent = exportControlText(view);
    const name = exportControlName(view);
    exportButton.setAttribute("aria-label", file === undefined ? `${name}。夹具未载入，不会写出替代内容` : name);
    if (file === undefined) {
      exportButton.setAttribute("aria-disabled", "true");
      exportStatus.dataset.state = "blocked";
      exportStatus.textContent = "夹具还没载入，导出不会写出替代内容。";
    } else {
      exportButton.removeAttribute("aria-disabled");
      if (exportStatus.dataset.state === "blocked") {
        delete exportStatus.dataset.state;
        exportStatus.textContent = "";
      }
    }
    const href = currentNavHref(view, hash);
    for (const link of workspace.querySelectorAll("a[href]")) {
      if (link.getAttribute("href") === href) link.setAttribute("aria-current", "true");
      else link.removeAttribute("aria-current");
    }
    if (treeViewNeedsDetailViews(treeViewFromHash(hash))) void ensureDetailViews().catch(() => undefined);
  };
}
