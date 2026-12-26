const FOCUSABLE_SELECTOR =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

function focusablesIn(root: HTMLElement): HTMLElement[] {
  return Array.from(root.querySelectorAll<HTMLElement>(FOCUSABLE_SELECTOR)).filter(
    (el) => !el.hidden && el.getClientRects().length > 0,
  );
}

export function trapShortcutHelpTab(event: KeyboardEvent, layer: HTMLElement, dialog: HTMLElement, closing: boolean): void {
  if (layer.hidden || closing || event.key !== "Tab") return;
  const items = focusablesIn(dialog);
  if (items.length === 0) {
    event.preventDefault();
    return;
  }
  const first = items[0]!;
  const last = items[items.length - 1]!;
  const active = document.activeElement;
  const inside = active instanceof HTMLElement && dialog.contains(active);
  if (event.shiftKey) {
    if (!inside || active === first) {
      event.preventDefault();
      last.focus();
    }
    return;
  }
  if (!inside || active === last) {
    event.preventDefault();
    first.focus();
  }
}

export function keepShortcutHelpFocusInside(event: FocusEvent, layer: HTMLElement, dialog: HTMLElement, closing: boolean): void {
  if (layer.hidden || closing) return;
  if (event.target instanceof HTMLElement && dialog.contains(event.target)) return;
  const items = focusablesIn(dialog);
  items[0]?.focus();
}
