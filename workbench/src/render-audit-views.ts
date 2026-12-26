/**
 * 命名工况与只改一项：只在打开 #cases / #factors（含对照层）时载入。
 * 只呈现已经发表的夹具。浏览器不求解。
 * 源码由 render-cases-view.ts、render-factors-view.ts 与 render-audit-shared.ts 组装。
 */
export { caseSection } from "./render-cases-view.ts";
export { factorSection } from "./render-factors-view.ts";
