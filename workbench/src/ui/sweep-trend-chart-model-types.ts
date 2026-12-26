export interface SweepTrendInputPoint {
  index: number;
  xRaw: string;
  values: Record<string, string>;
}

export interface SweepTrendSeriesSpec {
  key: string;
  label: string;
  unit: string;
  dash?: boolean;
}

export interface SweepTrendChartSpec {
  id: string;
  title: string;
  xLabel: string;
  yLabel: string;
  points: SweepTrendInputPoint[];
  series: SweepTrendSeriesSpec[];
  includeZeroBaseline?: boolean;
}

export interface SweepTrendMappedPoint {
  index: number;
  xRaw: string;
  yRaw: string;
  x: number;
  y: number;
  sx: number;
  sy: number;
  title: string;
}

export interface SweepTrendSegment {
  points: SweepTrendMappedPoint[];
  polyline: string;
  path: string;
}

export interface SweepTrendSeriesModel {
  key: string;
  label: string;
  unit: string;
  dash: boolean;
  validCount: number;
  segments: SweepTrendSegment[];
  points: SweepTrendMappedPoint[];
  publishedCells: string[];
}

export interface SweepTrendTick {
  value: number;
  label: string;
  sx: number;
  sy: number;
}

export interface SweepTrendChartModel {
  id: string;
  title: string;
  xLabel: string;
  yLabel: string;
  empty: boolean;
  emptyText: string;
  viewBox: string;
  width: number;
  height: number;
  plotLeft: number;
  plotRight: number;
  plotTop: number;
  plotBottom: number;
  xMin: number;
  xMax: number;
  yMin: number;
  yMax: number;
  xZeroSpan: boolean;
  yZeroSpan: boolean;
  zeroBaselineY: number | null;
  series: SweepTrendSeriesModel[];
  xTicks: SweepTrendTick[];
  yTicks: SweepTrendTick[];
  ariaLabel: string;
}