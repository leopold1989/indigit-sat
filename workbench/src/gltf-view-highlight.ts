import * as THREE from "three";
import { selectionHex, type NamedPart } from "./gltf-view-scene.ts";

export interface GltfHighlight {
  highlightMeshes: (meshes: readonly THREE.Mesh[]) => void;
  clearHighlight: () => void;
  stopHighlightFade: () => void;
  selectPrefix: (prefixButton: HTMLButtonElement, parts: readonly NamedPart[], draw: () => void) => void;
  selectPart: (prefixButton: HTMLButtonElement, part: NamedPart, parts: readonly NamedPart[], draw: () => void) => void;
  syncThemeColor: () => void;
}

export function createGltfHighlight(options: {
  draw: () => void;
  isDisposed: () => boolean;
  isPaused: () => boolean;
}): GltfHighlight {
  const highlights: THREE.LineSegments[] = [];
  let edgeMaterial: THREE.LineBasicMaterial | null = null;
  let highlightFade = 0;
  const stopHighlightFade = (): void => {
    if (highlightFade !== 0) cancelAnimationFrame(highlightFade);
    highlightFade = 0;
  };
  const clearHighlight = (): void => {
    stopHighlightFade();
    for (const line of highlights) {
      line.removeFromParent();
      line.geometry.dispose();
    }
    highlights.length = 0;
    edgeMaterial?.dispose();
    edgeMaterial = null;
  };
  const fadeHighlight = (material: THREE.LineBasicMaterial): void => {
    stopHighlightFade();
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      material.opacity = 1;
      options.draw();
      return;
    }
    material.opacity = 0;
    const start = performance.now();
    const step = (now: number): void => {
      if (options.isDisposed() || options.isPaused()) {
        highlightFade = 0;
        return;
      }
      const t = Math.min(1, (now - start) / 150);
      material.opacity = t;
      options.draw();
      highlightFade = t < 1 ? requestAnimationFrame(step) : 0;
    };
    highlightFade = requestAnimationFrame(step);
  };
  const highlightMeshes = (meshes: readonly THREE.Mesh[]): void => {
    clearHighlight();
    edgeMaterial = new THREE.LineBasicMaterial({
      color: selectionHex(),
      depthTest: false,
      depthWrite: false,
      transparent: true,
      opacity: 0,
    });
    for (const mesh of meshes) {
      const edges = new THREE.EdgesGeometry(mesh.geometry);
      const line = new THREE.LineSegments(edges, edgeMaterial);
      line.renderOrder = 10;
      mesh.add(line);
      highlights.push(line);
    }
    fadeHighlight(edgeMaterial);
  };
  const selectPrefix = (prefixButton: HTMLButtonElement, parts: readonly NamedPart[], draw: () => void): void => {
    clearHighlight();
    prefixButton.setAttribute("aria-current", "true");
    for (const part of parts) part.button.removeAttribute("aria-current");
    draw();
  };
  const selectPart = (prefixButton: HTMLButtonElement, part: NamedPart, parts: readonly NamedPart[], draw: () => void): void => {
    highlightMeshes(part.meshes);
    prefixButton.removeAttribute("aria-current");
    for (const item of parts) {
      if (item === part) item.button.setAttribute("aria-current", "true");
      else item.button.removeAttribute("aria-current");
    }
    draw();
  };
  const syncThemeColor = (): void => {
    if (edgeMaterial) edgeMaterial.color.set(selectionHex());
  };
  return { highlightMeshes, clearHighlight, stopHighlightFade, selectPrefix, selectPart, syncThemeColor };
}
