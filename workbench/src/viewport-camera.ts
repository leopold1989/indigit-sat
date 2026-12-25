import { isEditableShortcutTarget, type ShortcutTargetLike } from "./ui/shortcut-help.ts";

/** 方案几何默认取景：相对包围球半径的相机偏移。只用于显示，不是轨道解算。 */
export const GEOMETRY_CAMERA_OFFSET = { x: 3.2, y: 2.1, z: 3.5 } as const;

export const VIEWPORT_RESET_ANNOUNCEMENT = "已重置默认视角";

export const ACCESS_DEFAULT_CAMERA_PRESET = "beat" as const;

export type AccessCameraPreset = "beat" | "wide" | "satellite";

export interface Vec3 {
  x: number;
  y: number;
  z: number;
}

export interface CameraPose {
  position: Vec3;
  target: Vec3;
}

export interface ViewportResetKeyInput {
  key: string;
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
  target: ShortcutTargetLike | null;
  viewportFocused: boolean;
  shortcutDialogOpen: boolean;
  interactive: boolean;
}

export function cloneVec3(value: Vec3): Vec3 {
  return { x: value.x, y: value.y, z: value.z };
}

export function cloneCameraPose(pose: CameraPose): CameraPose {
  return { position: cloneVec3(pose.position), target: cloneVec3(pose.target) };
}

export function geometryFitRadius(size: Vec3): number {
  return Math.max(size.x, size.y, size.z, 0.05) * 0.5;
}

/** 由已显示网格的包围盒中心与半径得到默认相机位置和目标点。 */
export function defaultGeometryCameraPose(center: Vec3, radius: number): CameraPose {
  const safeRadius = Number.isFinite(radius) && radius > 0 ? radius : 0.025;
  return {
    position: {
      x: center.x + safeRadius * GEOMETRY_CAMERA_OFFSET.x,
      y: center.y + safeRadius * GEOMETRY_CAMERA_OFFSET.y,
      z: center.z + safeRadius * GEOMETRY_CAMERA_OFFSET.z,
    },
    target: cloneVec3(center),
  };
}

/** 幂等恢复默认相机位置与目标点。重复调用得到同一份默认姿态。 */
export function resetCameraPose(_current: CameraPose, defaults: CameraPose): CameraPose {
  return cloneCameraPose(defaults);
}

export function cameraPosesEqual(a: CameraPose, b: CameraPose, epsilon = 1e-9): boolean {
  return (
    Math.abs(a.position.x - b.position.x) <= epsilon &&
    Math.abs(a.position.y - b.position.y) <= epsilon &&
    Math.abs(a.position.z - b.position.z) <= epsilon &&
    Math.abs(a.target.x - b.target.x) <= epsilon &&
    Math.abs(a.target.y - b.target.y) <= epsilon &&
    Math.abs(a.target.z - b.target.z) <= epsilon
  );
}

/** 成像过境重置回到当前拍自己的视点，不是另解一条相机轨迹。 */
export function resetAccessCameraPreset(_current: AccessCameraPreset): AccessCameraPreset {
  return ACCESS_DEFAULT_CAMERA_PRESET;
}

export function isViewportResetKey(key: string): boolean {
  return key === "r" || key === "R";
}

/**
 * 仅在三维视口容器聚焦、且 WebGL 仍可交互时接受 R。
 * 输入框、文本框、修饰键和快捷键帮助打开时不触发。
 */
export function shouldResetViewportOnKey(input: ViewportResetKeyInput): boolean {
  if (!input.interactive || !input.viewportFocused || input.shortcutDialogOpen) return false;
  if (input.ctrlKey === true || input.metaKey === true || input.altKey === true) return false;
  if (!isViewportResetKey(input.key)) return false;
  if (isEditableShortcutTarget(input.target)) return false;
  return true;
}
