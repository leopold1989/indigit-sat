// 成像过境地球的示意着色。只使用已经发表的太阳方向，不求解轨道、光照、热或温度。
// 球体 UV 与 Three.js SphereGeometry 一致：北极在 +Y，u=0.5、v=0.5 是显示帧 +X。

export type Vec3 = readonly [number, number, number];
export type Rgb = readonly [number, number, number];

export const LAND_DEEP_BLUE: Rgb = [12, 20, 150];
export const LAND_SCARLET: Rgb = [200, 18, 32];
export const OCEAN_NIGHT: Rgb = [14, 72, 98];
export const OCEAN_DAY: Rgb = [40, 132, 176];
export const COAST: Rgb = [236, 242, 240];

/** 背阴一侧低于这个值是深蓝，朝阳一侧高于这个值是赤红。中间是过渡。 */
export const RAMP_LO = -0.8;
export const RAMP_HI = 0.8;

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

export function rampT(facing: number): number {
  const t = clamp((facing - RAMP_LO) / (RAMP_HI - RAMP_LO), 0, 1);
  return t * t * (3 - 2 * t);
}

export function landColor(facing: number): Rgb {
  return mixRgb(LAND_DEEP_BLUE, LAND_SCARLET, rampT(facing));
}

export function oceanColor(facing: number): Rgb {
  return mixRgb(OCEAN_NIGHT, OCEAN_DAY, rampT(facing));
}

/** 岸线盖住填充色，这样陆地和海洋在过渡带里仍能分开。 */
export function colorAt(land: boolean, coast: boolean, u: number, v: number, sunDisplay: Vec3): Rgb {
  if (coast) return COAST;
  const facing = sunFacing(sphereNormalFromUv(u, v), sunDisplay);
  return land ? landColor(facing) : oceanColor(facing);
}

function mixRgb(a: Rgb, b: Rgb, t: number): Rgb {
  return [
    Math.round(a[0] + (b[0] - a[0]) * t),
    Math.round(a[1] + (b[1] - a[1]) * t),
    Math.round(a[2] + (b[2] - a[2]) * t),
  ];
}

function normalize(v: Vec3): Vec3 {
  const len = Math.hypot(v[0], v[1], v[2]);
  if (len === 0) return [0, 1, 0];
  return [v[0] / len, v[1] / len, v[2] / len];
}

function clamp(value: number, lo: number, hi: number): number {
  return Math.min(hi, Math.max(lo, value));
}
