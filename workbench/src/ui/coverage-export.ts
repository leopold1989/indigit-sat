import { publishedMissingText as publishedText } from "./summary-export-format.ts";
import { COVERAGE_EXPORT_MARKDOWN_FILENAME } from "./coverage-export-constants.ts";
import { coverageExportCsvFilename, formatCoverageExportCsv } from "./coverage-export-csv.ts";
import { formatCoverageExportMarkdown } from "./coverage-export-markdown.ts";

export { COVERAGE_EXPORT_MISSING } from "./coverage-export-parse.ts";
export {
  COVERAGE_EXPORT_CSV_FILENAME,
  COVERAGE_EXPORT_HONESTY,
  COVERAGE_EXPORT_MARKDOWN_FILENAME,
  COVERAGE_EXPORT_SCOPE_NOTE,
} from "./coverage-export-constants.ts";
export { COVERAGE_EXPORT_CSV_HEADER } from "./coverage-export-csv.ts";

export function coverageExportMarkdownFilename(): string {
  return publishedText(COVERAGE_EXPORT_MARKDOWN_FILENAME);
}

export { coverageExportCsvFilename, formatCoverageExportCsv, formatCoverageExportMarkdown };