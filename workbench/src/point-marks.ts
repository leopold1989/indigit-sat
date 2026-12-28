export const maxPointNote = 240;

export interface PointMark {
  index: number;
  note: string;
}

export interface PointReview {
  marks: PointMark[];
  focus: number | null;
}

export interface PointSession extends PointReview {
  changed: () => void;
}

export function emptyPoints(): PointReview {
  return { marks: [], focus: null };
}
