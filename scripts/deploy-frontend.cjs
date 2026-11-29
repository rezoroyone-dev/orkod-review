const fs = require("fs");
const path = require("path");

const SOURCE = path.resolve("frontend/dist");
const TARGET = path.resolve("volumes/sites/phealing");

if (!fs.existsSync(SOURCE)) {
  console.error(`ERROR: Source directory not found: ${SOURCE}`);
  console.error("Run 'make build' first to generate the production bundle.");
  process.exit(1);
}

fs.rmSync(TARGET, { recursive: true, force: true });
fs.mkdirSync(TARGET, { recursive: true });

fs.cpSync(SOURCE, TARGET, { recursive: true });

console.log(`Frontend deployed: ${SOURCE} -> ${TARGET}`);
