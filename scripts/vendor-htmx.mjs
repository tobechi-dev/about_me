// Copies the pinned htmx distribution into web/static so the application can
// serve it from its own origin. Run with: npm run vendor:htmx
import { copyFile, mkdir, readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const packageJSON = JSON.parse(
  await readFile(path.join(root, "package.json"), "utf8"),
);
const pinnedVersion = packageJSON.devDependencies["htmx.org"];
const htmxPackagePath = path.join(root, "node_modules", "htmx.org");
const installed = JSON.parse(
  await readFile(path.join(htmxPackagePath, "package.json"), "utf8"),
);

if (installed.version !== pinnedVersion) {
  throw new Error(
    `htmx.org version mismatch: package.json pins ${pinnedVersion}, node_modules has ${installed.version}. Run npm ci.`,
  );
}

const targetDir = path.join(root, "web", "static", "js");
await mkdir(targetDir, { recursive: true });
await copyFile(
  path.join(htmxPackagePath, "dist", "htmx.min.js"),
  path.join(targetDir, "htmx.min.js"),
);
await copyFile(
  path.join(htmxPackagePath, "LICENSE"),
  path.join(targetDir, "htmx.LICENSE.txt"),
);

console.log(`Vendored htmx.org ${installed.version} into web/static/js`);
