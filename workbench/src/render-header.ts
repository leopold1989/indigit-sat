import { downloadFixtureFile } from "./download.ts";
import { h } from "./dom.ts";
import {
  exportFile,
  exportViewFromHash,
} from "./export-view.ts";
import type { LoadedExportText } from "./export-view.ts";
import { showsSimulatedBadge } from "./labels-first.ts";
import { lazyImport } from "./lazy-export-bind.ts";
import {
  createShortcutHelpTrigger,
  decideShortcutHelpAction,
  shortcutTargetFromEvent,
} from "./ui/shortcut-keys.ts";
import type { ShortcutHelp } from "./ui/shortcut-help.ts";
import type { ParsedCompare, ScreenFixture } from "./types.ts";

const loadShortcutHelp = lazyImport(() => import("./ui/shortcut-help.ts"));
const loadDisclosure = lazyImport(() => import("./render-disclosure.ts"));

export interface WorkbenchHeader {
  header: HTMLElement;
  exportButton: HTMLButtonElement;
  exportStatus: HTMLElement;
  provenanceNote: HTMLDetailsElement;
  shortcuts: () => ShortcutHelp;
}

export function createWorkbenchHeader(
  fixture: ScreenFixture,
  compare: ParsedCompare,
  loaded: LoadedExportText,
): WorkbenchHeader {
  const exportButton = h("button", {
    className: "primary",
    text: "导出主对照",
    attrs: { type: "button", id: "export-current" },
  });
  const exportStatus = h("span", {
    className: "export-status",
    attrs: { id: "export-status", role: "status", "aria-live": "polite", "aria-atomic": "true" },
  });
  exportButton.addEventListener("click", () => {
    const file = exportFile(exportViewFromHash(location.hash), loaded);
    if (file === undefined || exportButton.getAttribute("aria-disabled") === "true") {
      exportStatus.dataset.state = "blocked";
      exportStatus.textContent = "这一视图的夹具没有载入，没有导出。";
      return;
    }
    downloadFixtureFile(file.filename, file.body, file.mediaType);
    exportStatus.dataset.state = "done";
    exportStatus.textContent = `已导出 ${file.filename}。内容是已加载夹具，未验证，simulated。`;
  });

  const theme = h("button", {
    className: "ghost",
    text: "深色",
    attrs: { type: "button", "aria-pressed": "false", "aria-label": "切换到深色" },
  });
  theme.addEventListener("click", () => {
    const dark = document.body.classList.toggle("dark");
    theme.textContent = dark ? "浅色" : "深色";
    theme.setAttribute("aria-pressed", dark ? "true" : "false");
    theme.setAttribute("aria-label", dark ? "切换到浅色" : "切换到深色");
  });

  const badges = [
    h("span", { className: "badge badge-unverified", text: compare.scientificStatus === "unverified" ? "未验证" : compare.scientificStatus }),
  ];
  if (showsSimulatedBadge(compare)) {
    badges.push(h("span", { className: "badge badge-sim", text: "仿真" }));
  }
  const disclosure = h("details", { className: "status-note" }, [
    h("summary", { text: "说明" }),
  ]);
  const ensureDisclosure = (): void => {
    void loadDisclosure()
      .then((mod) => {
        mod.fillDisclosure(disclosure, fixture, compare);
      })
      .catch(() => {
        if (disclosure.querySelector("[data-disclosure-body]") !== null) return;
        disclosure.append(h("p", {
          attrs: { "data-disclosure-body": "true" },
          text: "说明没有载入。这里不编造数字，也不写出替代内容。",
        }));
      });
  };
  disclosure.addEventListener("toggle", () => {
    if (disclosure.open) ensureDisclosure();
  });
  ensureDisclosure();

  const provenanceNote = h("details", {
    className: "status-note provenance-summary",
    attrs: { id: "provenance-summary" },
  }, [
    h("summary", { text: "冻结基线与已加载夹具" }),
  ]);

  const shortcutTrigger = createShortcutHelpTrigger();
  let shortcuts: ShortcutHelp = {
    trigger: shortcutTrigger,
    isOpen: () => false,
    open: () => undefined,
    close: () => undefined,
  };
  let pendingShortcutOpen = false;
  const shortcutsReady = loadShortcutHelp()
    .then((mod) => {
      shortcuts = mod.mountShortcutHelp(shortcutTrigger);
      shortcutTrigger.removeEventListener("click", onEarlyShortcutClick);
      document.removeEventListener("keydown", onEarlyShortcutKey, true);
      if (pendingShortcutOpen) {
        pendingShortcutOpen = false;
        shortcuts.open();
      }
      return shortcuts;
    })
    .catch(() => shortcuts);
  const onEarlyShortcutClick = (): void => {
    pendingShortcutOpen = true;
    void shortcutsReady;
  };
  const onEarlyShortcutKey = (event: KeyboardEvent): void => {
    const action = decideShortcutHelpAction({
      event: {
        key: event.key,
        code: event.code,
        shiftKey: event.shiftKey,
        ctrlKey: event.ctrlKey,
        metaKey: event.metaKey,
        altKey: event.altKey,
      },
      target: shortcutTargetFromEvent(event),
      dialogOpen: false,
    });
    if (action !== "toggle") return;
    event.preventDefault();
    pendingShortcutOpen = true;
    void shortcutsReady;
  };
  shortcutTrigger.addEventListener("click", onEarlyShortcutClick);
  document.addEventListener("keydown", onEarlyShortcutKey, true);
  const header = h("header", { className: "top" }, [
    h("div", { className: "brand" }, [
      h("span", { className: "brand-mark", text: "SL", attrs: { "aria-hidden": "true" } }),
      h("div", {}, [h("strong", { text: "数字卫星" }), h("small", { text: "SATELLITE LAB" })]),
    ]),
    h("div", { className: "project" }, [
      h("h1", { text: `${compare.schemeA.id} / ${compare.schemeB.id}` }),
      h("small", { text: "已发表对照" }),
    ]),
    h("div", { className: "top-actions" }, [...badges, disclosure, provenanceNote, exportButton, exportStatus, shortcutTrigger, theme]),
  ]);

  return {
    header,
    exportButton,
    exportStatus,
    provenanceNote,
    shortcuts: () => shortcuts,
  };
}
