import type { AccessDocument } from "./parse-access.ts";
import { currentSampleIndex, stepSample } from "./access-view-math.ts";

export interface AccessClock {
  beat: number;
  elapsed: number;
  playing: boolean;
  frame: number;
  loop: boolean;
  reduceTimer: number;
}

export interface AccessPlayback {
  stopReduceTimer: () => void;
  pause: () => void;
  play: () => void;
  togglePlay: () => void;
  seekBySample: (delta: number) => void;
}

export function createAccessClock(): AccessClock {
  return { beat: 0, elapsed: 0, playing: false, frame: 0, loop: false, reduceTimer: 0 };
}

export function createAccessPlayback(args: {
  doc: AccessDocument;
  clock: AccessClock;
  draw: () => void;
  reduceMotion: () => boolean;
  halted: () => boolean;
}): AccessPlayback {
  const { doc, clock, draw, reduceMotion, halted } = args;

  const stopReduceTimer = (): void => {
    if (clock.reduceTimer !== 0) {
      window.clearTimeout(clock.reduceTimer);
      clock.reduceTimer = 0;
    }
  };
  const pause = (): void => {
    clock.playing = false;
    stopReduceTimer();
    draw();
  };
  const step = (now: number): void => {
    if (halted()) {
      clock.loop = false;
      return;
    }
    if (clock.playing && clock.frame !== 0) {
      const dt = Math.min(0.05, (now - clock.frame) / 1000);
      clock.elapsed += dt;
      const beat = doc.beats[clock.beat];
      if (beat && clock.elapsed >= beat.display_s) {
        if (clock.beat >= doc.beats.length - 1) {
          clock.playing = false;
          clock.elapsed = beat.display_s;
        } else {
          clock.beat += 1;
          clock.elapsed = 0;
        }
      }
    }
    clock.frame = now;
    draw();
    if (clock.playing) requestAnimationFrame(step);
    else clock.loop = false;
  };
  const playReduced = (): void => {
    stopReduceTimer();
    const tick = (): void => {
      if (!clock.playing) return;
      const moved = stepSample(doc, clock, 1);
      draw();
      if (!moved) {
        clock.playing = false;
        return;
      }
      clock.reduceTimer = window.setTimeout(tick, 450);
    };
    clock.reduceTimer = window.setTimeout(tick, 450);
  };
  const play = (): void => {
    if (halted()) return;
    const beat = doc.beats[clock.beat];
    const atEnd = beat !== undefined && clock.elapsed >= beat.display_s && clock.beat >= doc.beats.length - 1;
    const atLastSample = currentSampleIndex(doc, clock) >= doc.samples.length - 1;
    if (atEnd || atLastSample || (clock.elapsed === 0 && clock.beat !== 0)) {
      clock.beat = 0;
      clock.elapsed = 0;
    }
    clock.playing = true;
    clock.frame = 0;
    if (reduceMotion()) {
      clock.loop = false;
      playReduced();
      draw();
      return;
    }
    if (clock.loop) return;
    clock.loop = true;
    requestAnimationFrame(step);
  };
  const togglePlay = (): void => {
    if (clock.playing) pause();
    else play();
  };
  const seekBySample = (delta: number): void => {
    pause();
    stepSample(doc, clock, delta);
    draw();
  };

  return { stopReduceTimer, pause, play, togglePlay, seekBySample };
}
