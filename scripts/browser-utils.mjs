import { accessSync, constants, existsSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";

const require = createRequire(new URL("../frontend/package.json", import.meta.url));
const { chromium } = require("playwright");

export const VIEWPORT = { width: 1280, height: 900 };

export async function launchBrowser() {
  let executablePath = process.env.CHROME_PATH;
  if (!executablePath && !existsSync(chromium.executablePath())) {
    const candidates = [
      "/opt/google/chrome/chrome",
      "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
      ...(process.env.PATH || "").split(path.delimiter).filter(Boolean).flatMap((dir) =>
        ["chromium", "chromium-browser", "google-chrome", "google-chrome-stable"].map((name) => path.join(dir, name))),
    ];
    executablePath = candidates.find((candidate) => {
      try {
        accessSync(candidate, constants.X_OK);
        return true;
      } catch {
        return false;
      }
    });
  }
  return chromium.launch({
    ...(executablePath ? { executablePath } : {}),
    args: ["--no-sandbox", "--disable-gpu", "--hide-scrollbars", "--mute-audio"],
  });
}
