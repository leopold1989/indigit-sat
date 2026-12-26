import * as THREE from "three";
import type { AccessDocument, Triple } from "./parse-access.ts";

/** 成像过境几何线、标记与 frame→Three 轴映射。只读已发表坐标。 */

export function arcLines(doc: AccessDocument, eclipse: boolean, color: number): THREE.Line[] {
  const lines: THREE.Line[] = [];
  let run: Triple[] = [];
  const flush = (): void => {
    if (run.length > 1) lines.push(polyline(run, color, false));
    run = [];
  };
  for (let i = 0; i < doc.orbit_arc.length; i += 1) {
    const point = doc.orbit_arc[i];
    if (!point) continue;
    if (point.in_eclipse !== eclipse) {
      if (run.length > 0) {
        run.push(point.position_f_m);
        flush();
      }
      continue;
    }
    if (run.length === 0 && i > 0) {
      const prev = doc.orbit_arc[i - 1];
      if (prev) run.push(prev.position_f_m);
    }
    run.push(point.position_f_m);
  }
  flush();
  return lines;
}

export function polyline(points: Triple[], color: number, closed: boolean): THREE.Line {
  const vectors = points.map((point) => frameToThree(point));
  if (closed && vectors.length > 2) {
    const first = vectors[0];
    if (first) vectors.push(first.clone());
  }
  const geom = new THREE.BufferGeometry().setFromPoints(vectors);
  return new THREE.Line(geom, new THREE.LineBasicMaterial({ color }));
}

export function marker(position: Triple, radius: number, color: number): THREE.Mesh {
  const mesh = new THREE.Mesh(new THREE.SphereGeometry(radius, 20, 12), new THREE.MeshBasicMaterial({ color }));
  mesh.position.copy(frameToThree(position));
  return mesh;
}

export function segment(color: number): { line: THREE.Line; attr: THREE.BufferAttribute } {
  const geom = new THREE.BufferGeometry();
  const attr = new THREE.BufferAttribute(new Float32Array(6), 3);
  geom.setAttribute("position", attr);
  return { line: new THREE.Line(geom, new THREE.LineBasicMaterial({ color })), attr };
}

export function loop(color: number): { line: THREE.Line; attr: THREE.BufferAttribute } {
  const geom = new THREE.BufferGeometry();
  const attr = new THREE.BufferAttribute(new Float32Array(15), 3);
  geom.setAttribute("position", attr);
  return { line: new THREE.Line(geom, new THREE.LineBasicMaterial({ color, depthTest: false })), attr };
}

export function liftSurface(point: Triple, lift: number): Triple {
  const len = Math.hypot(point[0], Math.hypot(point[1], point[2]));
  if (len === 0) return point;
  const scale = (len + lift) / len;
  return [point[0] * scale, point[1] * scale, point[2] * scale];
}

export function frameToThree(v: Triple): THREE.Vector3 {
  return new THREE.Vector3(v[0], v[2], -v[1]);
}
