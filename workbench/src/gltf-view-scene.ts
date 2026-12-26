import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import {
  defaultGeometryCameraPose,
  geometryFitRadius,
  resetCameraPose,
  type CameraPose,
} from "./viewport-camera.ts";

export interface NamedPart {
  name: string;
  meshes: THREE.Mesh[];
  button: HTMLButtonElement;
}

export function bindPick(
  canvas: HTMLCanvasElement,
  camera: THREE.PerspectiveCamera,
  parts: readonly NamedPart[],
  selectPrefix: () => void,
  selectPart: (part: NamedPart) => void,
  signal: AbortSignal,
): void {
  const raycaster = new THREE.Raycaster();
  const pointer = new THREE.Vector2();
  let originX = 0;
  let originY = 0;
  let dragged = false;
  canvas.addEventListener("pointerdown", (event) => {
    originX = event.clientX;
    originY = event.clientY;
    dragged = false;
  }, { signal });
  canvas.addEventListener("pointermove", (event) => {
    if (event.buttons === 0) return;
    if (Math.hypot(event.clientX - originX, event.clientY - originY) > 5) dragged = true;
  }, { signal });
  canvas.addEventListener("pointerup", (event) => {
    if (dragged) return;
    const rect = canvas.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return;
    pointer.x = ((event.clientX - rect.left) / rect.width) * 2 - 1;
    pointer.y = -((event.clientY - rect.top) / rect.height) * 2 + 1;
    raycaster.setFromCamera(pointer, camera);
    const meshes = parts.flatMap((part) => part.meshes);
    const hit = raycaster.intersectObjects(meshes, false)[0]?.object;
    if (!(hit instanceof THREE.Mesh)) {
      selectPrefix();
      return;
    }
    const part = parts.find((item) => item.meshes.includes(hit));
    if (part === undefined) selectPrefix();
    else selectPart(part);
  }, { signal });
}

export function collectParts(root: THREE.Object3D): { name: string; meshes: THREE.Mesh[] }[] {
  const order: string[] = [];
  const groups = new Map<string, THREE.Mesh[]>();
  root.traverse((obj) => {
    if (!(obj instanceof THREE.Mesh) || obj.name.length === 0) return;
    const existing = groups.get(obj.name);
    if (existing === undefined) {
      order.push(obj.name);
      groups.set(obj.name, [obj]);
    } else {
      existing.push(obj);
    }
  });
  return order.map((name) => ({ name, meshes: groups.get(name) ?? [] }));
}

/** 只给已发表节点名配中文角色。不认识的名字保持原样。 */
export function partCaption(name: string): string {
  if (name === "body") return "本体 · body";
  if (name === "wing_pos_y" || name === "wing_neg_y") return `帆板 · ${name}`;
  if (name === "zenith_radiator") return `散热面 · ${name}`;
  return name;
}

export function selectionHex(): number {
  const raw = getComputedStyle(document.body).getPropertyValue("--text").trim();
  return new THREE.Color(raw.length > 0 ? raw : "#14161A").getHex();
}

export function frame(root: THREE.Object3D, camera: THREE.PerspectiveCamera, controls: OrbitControls): () => void {
  const box = new THREE.Box3().setFromObject(root);
  const size = box.getSize(new THREE.Vector3());
  const center = box.getCenter(new THREE.Vector3());
  const radius = geometryFitRadius({ x: size.x, y: size.y, z: size.z });
  const defaults = defaultGeometryCameraPose({ x: center.x, y: center.y, z: center.z }, radius);
  return () => {
    const pose: CameraPose = resetCameraPose(
      {
        position: { x: camera.position.x, y: camera.position.y, z: camera.position.z },
        target: { x: controls.target.x, y: controls.target.y, z: controls.target.z },
      },
      defaults,
    );
    camera.near = Math.max(radius / 80, 0.001);
    camera.far = Math.max(radius * 40, 10);
    camera.position.set(pose.position.x, pose.position.y, pose.position.z);
    camera.lookAt(pose.target.x, pose.target.y, pose.target.z);
    camera.updateProjectionMatrix();
    controls.target.set(pose.target.x, pose.target.y, pose.target.z);
    controls.update();
  };
}
