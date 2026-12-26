import * as THREE from "three";
import type { AccessSample } from "./parse-access.ts";
import { frameToThree, liftSurface } from "./access-view-math-geom.ts";

export interface Pose {
  position: THREE.Vector3;
  bodyX: THREE.Vector3;
  bodyY: THREE.Vector3;
  bodyZ: THREE.Vector3;
}

/** 成像过境卫星姿态、视线与足迹放置。插值只用于显示。 */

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
