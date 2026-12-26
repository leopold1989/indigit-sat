import * as THREE from "three";
import {
  accessViewportStatusState,
  accessViewportStatusText,
  addAccessLights,
  addAccessOrbitDecor,
  createAccessRenderer,
  disposeAccessEarth,
  idleHandle,
  loadAccessEarth,
  showWebGLUnavailable,
} from "./access-view-scene.ts";
import { byteMeter, markReadout } from "./state-line.ts";
import { FRAME_AXIS_MAP, type AccessDocument } from "./parse-access.ts";
import type { AccessMount } from "./render-access.ts";
import { writeReadout, writeSampleStatus } from "./render-access.ts";
import { bindAccessViewportKeys } from "./access-view-keys.ts";
import {
  clearViewportFallback,
  mountStillCurrent,
  viewportHost,
  type MountOptions,
  type ViewportHandle,
} from "./viewport-load.ts";
import { loadGltf } from "./load-gltf.ts";
import { bindWebGLContext, probeWebGL } from "./webgl-guard.ts";
import {
  orbitTime,
  placeBoresight,
  placeCamera,
  placeFootprint,
  placeSatellite,
  placeSegment,
  poseOf,
  readoutLines,
  sampleIndex,
  samplesAround,
  type CameraPreset,
} from "./access-view-math.ts";
import { createAccessClock, createAccessPlayback } from "./access-view-playback.ts";
import { loadAccessViewportMesh } from "./access-view-mount-mesh.ts";
import { bindAccessViewportLifecycle } from "./access-view-mount-lifecycle.ts";

// 这里只播放 Go 已经发表的位置、姿态轴、视线和功率。
// 样本之间的插值只平滑显示，读数仍用不晚于当前时刻的那一个样本。
// 地球影像是公开的自然色贴图。明暗只读已发表的太阳方向，陆地不再另染色。

export async function mountAccess(
  mount: AccessMount,
  doc: AccessDocument,
  options?: MountOptions,
): Promise<ViewportHandle | null> {
  if (!mountStillCurrent(options)) return null;
  if (doc.display.axis_map !== FRAME_AXIS_MAP) {
    markReadout(mount.status, "error", "读取失败。帧 F 的显示置换与工作台不一致，没有播放。");
    return idleHandle(mount);
  }
  const host = viewportHost(mount.canvas);
  if (!probeWebGL()) {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
  }
  let renderer: THREE.WebGLRenderer;
  try {
    renderer = createAccessRenderer(mount.canvas);
  } catch {
    showWebGLUnavailable(mount, host);
    return idleHandle(mount);
  }

  const scene = new THREE.Scene();
  scene.background = null;
  const sunDisplay = addAccessLights(scene, doc);

  const earthBundle = await loadAccessEarth(mount, doc, renderer, sunDisplay);
  if (!mountStillCurrent(options)) {
    disposeAccessEarth(earthBundle);
    renderer.dispose();
    return null;
  }
  scene.add(earthBundle.earth);
  if (earthBundle.atmosphere) scene.add(earthBundle.atmosphere);
  const { schematic, boresight, bodyAxis, footprint, satellite } = addAccessOrbitDecor(scene, doc);
  const meshReady = { current: false };

  const camera = new THREE.PerspectiveCamera(50, 1, 1000, 8e7);
  const clock = createAccessClock();
  let cameraPreset: CameraPreset = "beat";
  let paused = false;
  let disposed = false;
  let resumePlay = false;
  const reduceMotion = (): boolean => window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const draw = (): void => {
    if (disposed || paused) return;
    const beat = doc.beats[clock.beat];
    if (!beat) return;
    const orbitT = orbitTime(beat, clock.elapsed);
    const bracket = samplesAround(doc.samples, orbitT);
    const pose = poseOf(bracket.a, bracket.b, reduceMotion() ? 0 : bracket.u);
    placeSatellite(satellite, pose, doc.display.satellite_scale, beat.show_satellite && meshReady.current);
    schematic.visible = beat.show_schematic;
    const shown = bracket.a;
    placeSegment(bodyAxis, pose.position, pose.bodyZ, doc.display.body_axis_length_m, beat.show_satellite);
    placeBoresight(boresight, shown, pose.position, doc.display.surface_line_lift_m);
    placeFootprint(footprint, shown, doc.display.surface_line_lift_m);
    placeCamera(camera, beat, clock.elapsed, pose.position, doc, cameraPreset, reduceMotion());
    writeReadout(mount.readout, beat.label, shown.phase_label, readoutLines(shown));
    writeSampleStatus(mount.sampleStatus, sampleIndex(doc.samples, shown), doc.samples.length, shown.time_s, shown.satellite_in_eclipse);
    mount.beatLabel.textContent = beat.label;
    mount.beatButtons.forEach((button, index) => {
      const on = index === clock.beat;
      button.setAttribute("aria-pressed", on ? "true" : "false");
    });
    mount.cameraWide.setAttribute("aria-pressed", cameraPreset === "wide" ? "true" : "false");
    mount.cameraSatellite.setAttribute("aria-pressed", cameraPreset === "satellite" ? "true" : "false");
    renderer.render(scene, camera);
  };
  const resize = (): void => {
    const view = mount.canvas.parentElement;
    const width = Math.max(1, view?.clientWidth ?? mount.canvas.clientWidth);
    const height = Math.max(1, view?.clientHeight ?? 480);
    renderer.setSize(width, height, false);
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
    draw();
  };
  resize();
  const view = mount.canvas.parentElement;
  const observer = view ? new ResizeObserver(() => resize()) : null;
  if (view && observer) observer.observe(view);

  const playback = createAccessPlayback({
    doc,
    clock,
    draw,
    reduceMotion,
    halted: () => disposed || paused,
  });
  const { stopReduceTimer, pause, play, togglePlay, seekBySample } = playback;
  const abort = new AbortController();
  mount.play.addEventListener("click", play, { signal: abort.signal });
  mount.pause.addEventListener("click", pause, { signal: abort.signal });
  mount.replay.addEventListener("click", () => {
    clock.beat = 0;
    clock.elapsed = 0;
    play();
  }, { signal: abort.signal });
  mount.beatButtons.forEach((button, index) => {
    button.addEventListener("click", () => {
      pause();
      clock.beat = index;
      clock.elapsed = 0;
      draw();
    }, { signal: abort.signal });
  });
  let interactive = true;
  bindAccessViewportKeys({
    mount,
    abort,
    draw,
    togglePlay,
    seekBySample,
    getCameraPreset: () => cameraPreset,
    setCameraPreset: (preset) => {
      cameraPreset = preset;
    },
    isInteractive: () => interactive,
    isDisposed: () => disposed,
    isPaused: () => paused,
  });

  markReadout(mount.status, accessViewportStatusState(earthBundle.earthNote), accessViewportStatusText(doc, earthBundle.earthNote));
  if (host) clearViewportFallback(host);
  draw();

  const meshOk = await loadAccessViewportMesh({
    mount,
    satellite,
    meshReady,
    draw,
    disposed: () => disposed,
    mountOptions: options,
    scene,
    renderer,
    abort,
    observer,
    stopReduceTimer,
    byteMeter,
    loadGltf,
  });
  if (!meshOk) return null;

  return bindAccessViewportLifecycle({
    bindWebGLContext,
    mount,
    canvas: mount.canvas,
    host,
    scene,
    renderer,
    observer,
    abort,
    stopReduceTimer,
    resize,
    play,
    getClockPlaying: () => clock.playing,
    setClockPlaying: (playing) => {
      clock.playing = playing;
    },
    setClockLoop: (loop) => {
      clock.loop = loop;
    },
    pause,
    setPaused: (value) => {
      paused = value;
    },
    setInteractive: (value) => {
      interactive = value;
    },
    getResumePlay: () => resumePlay,
    setResumePlay: (value) => {
      resumePlay = value;
    },
    isDisposed: () => disposed,
    setDisposed: (value) => {
      disposed = value;
    },
  });
}