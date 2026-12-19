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

const checkOnly = process.argv.includes("--check");

if (installed.version !== pinnedVersion) {
  throw new Error(
    `htmx.org version mismatch: package.json pins ${pinnedVersion}, node_modules has ${installed.version}. Run npm ci.`,
  );
}

const targetDir = path.join(root, "web", "static", "js");
const files = [
  {
    source: path.join(htmxPackagePath, "dist", "htmx.min.js"),
    target: path.join(targetDir, "htmx.min.js"),
  },
  {
    source: path.join(htmxPackagePath, "LICENSE"),
    target: path.join(targetDir, "htmx.LICENSE.txt"),
  },
];

if (checkOnly) {
  let stale = false;
  for (const file of files) {
    let vendored;
    try {
      vendored = await readFile(file.target);
    } catch (error) {
      if (error.code !== "ENOENT") throw error;
      console.error(
        `Missing vendored htmx file: ${path.relative(root, file.target)}`,
      );
      stale = true;
      continue;
    }
    if (!vendored.equals(await readFile(file.source))) {
      console.error(
        `Stale vendored htmx file: ${path.relative(root, file.target)}`,
      );
      stale = true;
    }
  }
  if (stale) {
    console.error(
      `Run make vendor-js to refresh from htmx.org ${installed.version}.`,
    );
    process.exit(1);
  }
  console.log(`Vendored htmx.org ${installed.version} files are up to date`);
} else {
  await mkdir(targetDir, { recursive: true });
  for (const file of files) {
    await copyFile(file.source, file.target);
  }
  console.log(`Vendored htmx.org ${installed.version} into web/static/js`);
}
