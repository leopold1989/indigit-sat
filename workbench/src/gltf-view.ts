import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";
import { readGltfMeta } from "./gltf-meta.ts";
import { COLOR_NOTE, GEOMETRY_AUTHORITY_NOTE, VIEWPORT_LIGHT_NOTE } from "./labels.ts";
import type { GltfMeta } from "./types.ts";

export interface GltfMount {
  canvas: HTMLCanvasElement;
  status: HTMLElement;
  legend: HTMLElement;
  reset: HTMLButtonElement;
  url: string;
}

export async function mountGltf(mount: GltfMount): Promise<void> {
  let meta: GltfMeta;
  try {
    const response = await fetch(mount.url);
    if (!response.ok) throw new Error(`无法读取 ${mount.url}（${String(response.status)}）`);
    meta = readGltfMeta(await response.json());
    writeMeta(mount, meta, "");
  } catch (error) {
    mount.status.textContent = `glTF 没有载入。${messageOf(error)}`;
    mount.reset.disabled = true;
    return;
  }

  let renderer: THREE.WebGLRenderer;
  try {
    renderer = new THREE.WebGLRenderer({ canvas: mount.canvas, antialias: true });
  } catch (error) {
    writeMeta(mount, meta, `视口没有建立。${messageOf(error)}`);
    mount.reset.disabled = true;
    return;
  }

  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
  renderer.setClearColor(0x10171c, 1);
  renderer.outputColorSpace = THREE.SRGBColorSpace;

  const scene = new THREE.Scene();
  scene.background = new THREE.Color(0x10171c);
  const hemi = new THREE.HemisphereLight(0xeaf1f2, 0x10171c, 0.9);
  const key = new THREE.DirectionalLight(0xffffff, 1.15);
  key.position.set(1.6, 2.2, 1.4);
  scene.add(hemi, key);

  const camera = new THREE.PerspectiveCamera(35, 1, 0.01, 100);
  const controls = new OrbitControls(camera, mount.canvas);
  controls.enableDamping = false;
  const draw = (): void => {
    renderer.render(scene, camera);
  };
  controls.addEventListener("change", draw);

  const view = mount.canvas.parentElement;
  const resize = (): void => {
    const width = Math.max(1, view?.clientWidth ?? mount.canvas.clientWidth);
    const height = Math.max(1, view?.clientHeight ?? 320);
    renderer.setSize(width, height, false);
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    draw();
  };
  resize();
  const observer = view ? new ResizeObserver(() => resize()) : null;
  if (view && observer) observer.observe(view);

  let fit = (): void => undefined;
  try {
    const gltf = await new GLTFLoader().loadAsync(mount.url);
    scene.add(gltf.scene);
    fit = frame(gltf.scene, camera, controls);
    fit();
    draw();
    writeMeta(mount, meta, "");
  } catch (error) {
    writeMeta(mount, meta, `Three.js 没有显示网格。${messageOf(error)}`);
    mount.reset.disabled = true;
  }

  mount.reset.addEventListener("click", () => {
    fit();
    draw();
  });

  window.addEventListener("pagehide", () => {
    observer?.disconnect();
    controls.dispose();
    renderer.dispose();
  });
}

function frame(root: THREE.Object3D, camera: THREE.PerspectiveCamera, controls: OrbitControls): () => void {
  const box = new THREE.Box3().setFromObject(root);
  const size = box.getSize(new THREE.Vector3());
  const center = box.getCenter(new THREE.Vector3());
  const radius = Math.max(size.x, size.y, size.z, 0.05) * 0.5;
  const offset = new THREE.Vector3(radius * 3.2, radius * 2.1, radius * 3.5);
  return () => {
    camera.near = Math.max(radius / 80, 0.001);
    camera.far = Math.max(radius * 40, 10);
    camera.position.copy(center).add(offset);
    camera.lookAt(center);
    camera.updateProjectionMatrix();
    controls.target.copy(center);
    controls.update();
  };
}

function writeMeta(mount: GltfMount, meta: GltfMeta, problem: string): void {
  const lines = [
    `scientific_status ${meta.scientificStatus}`,
    `output_marking ${meta.outputMarking}`,
    `geometry_authority ${meta.geometryAuthority}`,
    `scheme_id ${meta.schemeId}`,
    `frozen_identity ${meta.frozenIdentity}`,
    `model_id ${meta.modelId}`,
    `units ${meta.units}`,
    meta.bodyFrame,
    meta.axisMap,
    GEOMETRY_AUTHORITY_NOTE,
    VIEWPORT_LIGHT_NOTE,
    COLOR_NOTE,
    meta.colorNote,
  ];
  if (problem.length > 0) lines.push(problem);
  mount.status.textContent = lines.join("\n");
  const nodes = meta.nodeNames.length > 0 ? meta.nodeNames.join("、") : "缺失";
  const materials = meta.materialNames.length > 0 ? meta.materialNames.join("、") : "缺失";
  mount.legend.textContent = `节点：${nodes}。材质：${materials}。`;
}

function messageOf(error: unknown): string {
  return error instanceof Error ? error.message : "未知错误";
}
