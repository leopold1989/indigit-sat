import * as THREE from "three";
import type { AccessBeat, AccessDocument, AccessSample, Triple } from "./parse-access.ts";

export type CameraPreset = "beat" | "wide" | "satellite";

// 远景仍用已发表的 wide_camera_f_m。只把透视张角收到 36°，让地球盘约占画面高度的七成。不是新的相机解算。
export const WIDE_VIEW_FOV_DEG = 36;

export interface Bracket {
  a: AccessSample;
  b: AccessSample;
  u: number;
}

export interface Pose {
  position: THREE.Vector3;
  bodyX: THREE.Vector3;
  bodyY: THREE.Vector3;
  bodyZ: THREE.Vector3;
}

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

export function samplesAround(samples: AccessSample[], time: number): Bracket {
  const first = samples[0];
  const last = samples[samples.length - 1];
  if (!first || !last) throw new Error("没有样本");
  if (time <= first.time_s) return { a: first, b: first, u: 0 };
  if (time >= last.time_s) return { a: last, b: last, u: 0 };
  let lo = 0;
  let hi = samples.length - 1;
  while (lo + 1 < hi) {
    const mid = (lo + hi) >> 1;
    const sample = samples[mid];
    if (!sample || sample.time_s > time) hi = mid;
    else lo = mid;
  }
  const a = samples[lo] ?? first;
  const b = samples[hi] ?? a;
  const span = b.time_s - a.time_s;
  return { a, b, u: span <= 0 ? 0 : (time - a.time_s) / span };
}

export function poseOf(a: AccessSample, b: AccessSample, u: number): Pose {
  const position = frameToThree(a.position_f_m).lerp(frameToThree(b.position_f_m), u);
  const bodyX = frameToThree(a.body_x_f).lerp(frameToThree(b.body_x_f), u).normalize();
  const bodyY = frameToThree(a.body_y_f).lerp(frameToThree(b.body_y_f), u);
  bodyY.addScaledVector(bodyX, -bodyX.dot(bodyY)).normalize();
  const bodyZ = new THREE.Vector3().crossVectors(bodyX, bodyY).normalize();
  return { position, bodyX, bodyY, bodyZ };
}

export function placeSatellite(group: THREE.Group, pose: Pose, scale: number, visible: boolean): void {
  const gltfX = pose.bodyX;
  const gltfY = pose.bodyZ.clone().multiplyScalar(-1);
  const gltfZ = pose.bodyY;
  const basis = new THREE.Matrix4().makeBasis(gltfX, gltfY, gltfZ);
  basis.scale(new THREE.Vector3(scale, scale, scale));
  basis.setPosition(pose.position);
  group.matrix.copy(basis);
  group.matrixAutoUpdate = false;
  group.matrixWorldNeedsUpdate = true;
  group.visible = visible;
}

export function placeSegment(
  item: { line: THREE.Line; attr: THREE.BufferAttribute },
  origin: THREE.Vector3,
  direction: THREE.Vector3,
  length: number,
  visible: boolean,
): void {
  const end = origin.clone().addScaledVector(direction, length);
  item.attr.setXYZ(0, origin.x, origin.y, origin.z);
  item.attr.setXYZ(1, end.x, end.y, end.z);
  item.attr.needsUpdate = true;
  item.line.visible = visible;
}

export function placeBoresight(item: { line: THREE.Line; attr: THREE.BufferAttribute }, sample: AccessSample, origin: THREE.Vector3, lift: number): void {
  const show = sample.draw_boresight && sample.intersection_present;
  item.line.visible = show;
  if (!show) return;
  const end = frameToThree(liftSurface(sample.intersection_f_m, lift));
  item.attr.setXYZ(0, origin.x, origin.y, origin.z);
  item.attr.setXYZ(1, end.x, end.y, end.z);
  item.attr.needsUpdate = true;
}

export function placeFootprint(item: { line: THREE.Line; attr: THREE.BufferAttribute }, sample: AccessSample, lift: number): void {
  const show = sample.draw_footprint && sample.footprint_f_m.length >= 4;
  item.line.visible = show;
  if (!show) return;
  for (let i = 0; i < 4; i += 1) {
    const point = sample.footprint_f_m[i];
    if (!point) return;
    const v = frameToThree(liftSurface(point, lift));
    item.attr.setXYZ(i, v.x, v.y, v.z);
  }
  const first = sample.footprint_f_m[0];
  if (!first) return;
  const closed = frameToThree(liftSurface(first, lift));
  item.attr.setXYZ(4, closed.x, closed.y, closed.z);
  item.attr.needsUpdate = true;
}

export function placeCamera(
  camera: THREE.PerspectiveCamera,
  beat: AccessBeat,
  elapsed: number,
  satellite: THREE.Vector3,
  doc: AccessDocument,
  preset: CameraPreset,
  snap: boolean,
): void {
  let position: THREE.Vector3;
  let look: THREE.Vector3;
  const viewpoint = preset === "wide" ? "wide" : preset === "satellite" ? "slew" : beat.viewpoint;
  if (viewpoint === "magnify") {
    position = magnifyCamera(doc, beat, elapsed, snap);
    look = frameToThree(doc.magnify.look_at_f_m);
    camera.fov = 50;
    camera.near = 200;
    camera.far = 2.5e6;
  } else if (viewpoint === "wide") {
    position = frameToThree(doc.display.wide_camera_f_m);
    look = new THREE.Vector3();
    camera.fov = WIDE_VIEW_FOV_DEG;
    camera.near = 10000;
    camera.far = 8e7;
  } else {
    position = satellite.clone().add(frameToThree(doc.display.slew_camera_offset_f_m));
    look = satellite.clone();
    camera.fov = 50;
    camera.near = 1000;
    camera.far = 5e7;
  }
  camera.position.copy(position);
  camera.lookAt(look);
  camera.updateProjectionMatrix();
}

export function magnifyCamera(doc: AccessDocument, beat: AccessBeat, elapsed: number, snap: boolean): THREE.Vector3 {
  const path = doc.magnify.camera_f_m;
  const last = path.length - 1;
  const u = beat.display_s <= 0 ? 1 : Math.min(1, Math.max(0, elapsed / beat.display_s));
  if (snap) {
    const point = path[Math.round(u * last)] ?? path[0];
    return point ? frameToThree(point) : new THREE.Vector3();
  }
  const x = u * last;
  const index = Math.min(last - 1, Math.floor(x));
  const local = x - index;
  const a = path[index];
  const b = path[index + 1] ?? a;
  if (!a || !b) return new THREE.Vector3();
  return frameToThree(a).lerp(frameToThree(b), local);
}

export function orbitTime(beat: AccessBeat, elapsed: number): number {
  if (beat.display_s <= 0 || beat.orbit_t0_s === beat.orbit_t1_s) return beat.orbit_t0_s;
  const u = Math.min(1, Math.max(0, elapsed / beat.display_s));
  return beat.orbit_t0_s + (beat.orbit_t1_s - beat.orbit_t0_s) * u;
}

export function sampleIndex(samples: AccessSample[], sample: AccessSample): number {
  const index = samples.indexOf(sample);
  return index < 0 ? 0 : index;
}

export function currentSampleIndex(doc: AccessDocument, clock: { beat: number; elapsed: number }): number {
  const beat = doc.beats[clock.beat];
  if (!beat) return 0;
  const bracket = samplesAround(doc.samples, orbitTime(beat, clock.elapsed));
  return sampleIndex(doc.samples, bracket.a);
}

export function beatIndexForTime(doc: AccessDocument, time: number, prefer: number): number {
  const preferred = doc.beats[prefer];
  if (preferred && time + 1e-9 >= preferred.orbit_t0_s && time - 1e-9 <= preferred.orbit_t1_s) return prefer;
  for (let i = 0; i < doc.beats.length; i += 1) {
    const beat = doc.beats[i];
    if (!beat) continue;
    if (time + 1e-9 >= beat.orbit_t0_s && time - 1e-9 <= beat.orbit_t1_s) return i;
  }
  return prefer;
}

export function seekSample(doc: AccessDocument, clock: { beat: number; elapsed: number }, index: number): void {
  const sample = doc.samples[index];
  if (!sample) return;
  const beatIndex = beatIndexForTime(doc, sample.time_s, clock.beat);
  const beat = doc.beats[beatIndex];
  clock.beat = beatIndex;
  if (!beat || beat.display_s <= 0 || beat.orbit_t0_s === beat.orbit_t1_s) {
    clock.elapsed = 0;
    return;
  }
  const span = beat.orbit_t1_s - beat.orbit_t0_s;
  const u = span === 0 ? 0 : Math.min(1, Math.max(0, (sample.time_s - beat.orbit_t0_s) / span));
  clock.elapsed = beat.display_s * u;
}

export function stepSample(doc: AccessDocument, clock: { beat: number; elapsed: number }, delta: number): boolean {
  const current = currentSampleIndex(doc, clock);
  const next = Math.min(doc.samples.length - 1, Math.max(0, current + delta));
  if (next === current) return false;
  seekSample(doc, clock, next);
  return true;
}

export function readoutLines(sample: AccessSample): string[] {
  const eclipse = sample.satellite_in_eclipse ? "卫星在地影里" : "卫星在日照里";
  return [
    `ψ ${sample.psi_rad.toFixed(4)} rad · t ${sample.time_s.toFixed(1)} s · ${eclipse}`,
    `万向架沿迹 ${sample.gimbal_along_rad.toFixed(3)} rad · 跨轨 ${sample.gimbal_cross_rad.toFixed(3)} rad${sample.gimbal_saturated ? " · 已到假定限度" : ""}`,
    `本体转角 ${sample.body_slew_rad.toFixed(3)} rad · 本体 +Z 与视线 ${sample.body_boresight_separation_rad.toFixed(3)} rad`,
    `离底角 ${sample.boresight_off_nadir_rad.toFixed(3)} rad`,
    `样本发电 ${sample.sample_generation_w.toFixed(3)} W · 巡航同 ψ ${sample.cruise_generation_w.toFixed(3)} W · 变化 ${sample.generation_change_w.toFixed(3)} W`,
    `样本功率裕度 ${sample.sample_power_margin_w.toFixed(3)} W · 巡航同 ψ ${sample.cruise_power_margin_w.toFixed(3)} W · 变化 ${sample.power_margin_change_w.toFixed(3)} W`,
    `区间负载 ${sample.interval_load_name} ${sample.interval_load_w.toFixed(3)} W · assumed`,
    "不是轨道平均账本，也不是已验证的 GSD。",
  ];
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
