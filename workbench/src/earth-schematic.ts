// 成像过境地球的显示帧。只使用已经发表的太阳方向，不求解轨道、光照、热或温度。
// 球体 UV 与 Three.js SphereGeometry 一致：北极在 +Y，u=0.5、v=0.5 是显示帧 +X。
// 贴图按这套 UV 铺在轨道几何帧上，不是地固坐标，也没有历元。

export type Vec3 = readonly [number, number, number];

/** 晨昏过渡的两端。低于低端是夜，高于高端是昼。中间是柔和过渡，不是陆地换色。 */
export const TERMINATOR_LO = -0.18;
export const TERMINATOR_HI = 0.45;

/** 夜侧保留一点影像亮度，让大陆轮廓还在，但不把陆地染成别的颜色。 */
export const NIGHT_FILL = 0.08;

/** 与夹具 display.axis_map 相同：three_xyz = (frame_f_x, frame_f_z, -frame_f_y)。只用于显示。 */
export function frameToDisplay(frame: Vec3): Vec3 {
  return [frame[0], frame[2], -frame[1]];
}

export function sphereNormalFromUv(u: number, v: number): Vec3 {
  const theta = (1 - v) * Math.PI;
  const phi = u * Math.PI * 2;
  const ring = Math.sin(theta);
  return [-Math.cos(phi) * ring, Math.cos(theta), Math.sin(phi) * ring];
}

export function uvFromDisplayNormal(normal: Vec3): { u: number; v: number } {
  const [x, y, z] = normalize(normal);
  const theta = Math.acos(clamp(y, -1, 1));
  const v = 1 - theta / Math.PI;
  let phi = Math.atan2(z, -x);
  if (phi < 0) phi += Math.PI * 2;
  return { u: phi / (Math.PI * 2), v };
}

export function sunFacing(normal: Vec3, sunDisplay: Vec3): number {
  const n = normalize(normal);
  const s = normalize(sunDisplay);
  return n[0] * s[0] + n[1] * s[1] + n[2] * s[2];
}

/** 1 是向阳，0 是背阴。平滑插值，供着色器与测试共用。 */
export function terminatorWeight(facing: number): number {
  const t = clamp((facing - TERMINATOR_LO) / (TERMINATOR_HI - TERMINATOR_LO), 0, 1);
  return t * t * (3 - 2 * t);
}

function normalize(v: Vec3): Vec3 {
  const len = Math.hypot(v[0], v[1], v[2]);
  if (len === 0) return [0, 1, 0];
  return [v[0] / len, v[1] / len, v[2] / len];
}

function clamp(value: number, lo: number, hi: number): number {
  return Math.min(hi, Math.max(lo, value));
}
