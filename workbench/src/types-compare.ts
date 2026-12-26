export interface CompareCell {
  raw: string;
  present: boolean;
}

export interface CompareRow {
  kind: "value" | "auxiliary";
  name: string;
  unit: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

export interface DomainLine {
  model: string;
  text: string;
}

export interface LedgerRow {
  name: string;
  unit: string;
  role: string;
  sign: string;
  owner: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

/** 账本旁的地影焦耳行。单元格是命令行原文，这里不换算，也不加入功率裕度。 */
export interface EclipseEnergyRow {
  name: string;
  unit: string;
  role: string;
  sign: string;
  owner: string;
  marking: string;
  schemeA: CompareCell;
  schemeB: CompareCell;
  difference: CompareCell;
}

export interface RefinementRow {
  name: string;
  unit: string;
  scheme: string;
  baseSamples: string;
  fineSamples: string;
  base: CompareCell;
  fine: CompareCell;
  absDelta: CompareCell;
}

export interface SchemeSide {
  id: string;
  frozenIdentity: string;
  sourceSha256: string;
}

/** 命令行 case_factor 行。数值保留原文，这里不换算。 */
export interface CaseFactorLine {
  factor: string;
  path: string;
  value: string;
  unit: string;
  source: string;
}

/** 命令行文本的结构化副本。单元格保留原文，这里不计算差值。 */
export interface ParsedCompare {
  modelId: string;
  scientificStatus: string;
  outputMarking: string;
  nodeKind: string;
  betaMapping: string;
  differenceClass: string;
  singleFactor: string;
  schemeA: SchemeSide;
  schemeB: SchemeSide;
  changedInputs: string[];
  derivedFactor: string;
  derivedBase: string;
  derivedOther: string;
  derivedSource: string;
  samplesPerOrbit: string;
  sampleSpan: string;
  sharedSampleTimes: string;
  samplePsiFormula: string;
  sampleTimesSha256: string;
  samplePsiFirstRad: string;
  samplePsiLastRad: string;
  refinementSamples: string;
  refinementMarking: string;
  rows: CompareRow[];
  auxiliary: CompareRow[];
  domains: DomainLine[];
  ledger: LedgerRow[];
  eclipseEnergy: EclipseEnergyRow[];
  eclipseVerdictA: string;
  eclipseVerdictB: string;
  refinement: RefinementRow[];
  notes: string[];
  /** 命令行 unchanged_quantities 的原文。空字符串表示这一对照没有该行。 */
  unchangedQuantities: string;
  /** 命名工况才有。空字符串表示这一对照不是工况。 */
  analysisCase: string;
  analysisCaseLabel: string;
  caseBase: string;
  caseFactors: CaseFactorLine[];
}