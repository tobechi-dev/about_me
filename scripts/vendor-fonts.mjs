// Copies the pinned self-hosted font subsets and their licences into
// web/static/fonts so the application serves them from its own origin. Run
// with: npm run vendor:fonts
import { copyFile, mkdir, readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const packageJSON = JSON.parse(
  await readFile(path.join(root, "package.json"), "utf8"),
);
const pins = packageJSON.devDependencies;
const checkOnly = process.argv.includes("--check");

const packages = [
  {
    name: "@fontsource-variable/fraunces",
    version: pins["@fontsource-variable/fraunces"],
    files: [
      {
        source: "files/fraunces-latin-wght-normal.woff2",
        target: "fraunces-latin-wght-normal.woff2",
      },
      { source: "LICENSE", target: "fraunces.LICENSE.txt" },
    ],
  },
  {
    name: "@fontsource-variable/manrope",
    version: pins["@fontsource-variable/manrope"],
    files: [
      {
        source: "files/manrope-latin-wght-normal.woff2",
        target: "manrope-latin-wght-normal.woff2",
      },
      { source: "LICENSE", target: "manrope.LICENSE.txt" },
    ],
  },
  {
    name: "@fontsource/ibm-plex-mono",
    version: pins["@fontsource/ibm-plex-mono"],
    files: [
      {
        source: "files/ibm-plex-mono-latin-400-normal.woff2",
        target: "ibm-plex-mono-latin-400-normal.woff2",
      },
      {
        source: "files/ibm-plex-mono-latin-500-normal.woff2",
        target: "ibm-plex-mono-latin-500-normal.woff2",
      },
      { source: "LICENSE", target: "ibm-plex-mono.LICENSE.txt" },
    ],
  },
];

const targetDir = path.join(root, "web", "static", "fonts");
const vendored = [];

for (const fontPackage of packages) {
  if (!fontPackage.version) {
    throw new Error(
      `${fontPackage.name} is missing from package.json devDependencies.`,
    );
  }

  const packagePath = path.join(root, "node_modules", ...fontPackage.name.split("/"));
  const installed = JSON.parse(
    await readFile(path.join(packagePath, "package.json"), "utf8"),
  );
  if (installed.version !== fontPackage.version) {
    throw new Error(
      `${fontPackage.name} version mismatch: package.json pins ${fontPackage.version}, node_modules has ${installed.version}. Run npm ci.`,
    );
  }

  for (const file of fontPackage.files) {
    vendored.push({
      source: path.join(packagePath, file.source),
      target: path.join(targetDir, file.target),
    });
  }
}

if (checkOnly) {
  let stale = false;
  for (const file of vendored) {
    let existing;
    try {
      existing = await readFile(file.target);
    } catch (error) {
      if (error.code !== "ENOENT") throw error;
      console.error(
        `Missing vendored font file: ${path.relative(root, file.target)}`,
      );
      stale = true;
      continue;
    }
    if (!existing.equals(await readFile(file.source))) {
      console.error(
        `Stale vendored font file: ${path.relative(root, file.target)}`,
      );
      stale = true;
    }
  }
  if (stale) {
    console.error("Run make vendor-fonts to refresh the self-hosted fonts.");
    process.exit(1);
  }
  console.log("Vendored font files are up to date");
} else {
  await mkdir(targetDir, { recursive: true });
  for (const file of vendored) {
    await copyFile(file.source, file.target);
  }
  console.log(`Vendored ${vendored.length} font files into web/static/fonts`);
}
