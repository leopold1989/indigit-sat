import { symlinkSync, unlinkSync } from "node:fs";

// @typescript/typescript6 depends on a TypeScript 6 build that also ships a `tsc` bin.
// Keep the `tsc` users run pointed at the locked TypeScript 7.0.2 package.
const link = new URL("../node_modules/.bin/tsc", import.meta.url);
unlinkSync(link);
symlinkSync("../typescript/bin/tsc", link);
