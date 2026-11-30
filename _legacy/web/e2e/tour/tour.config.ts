import { defineConfig, devices } from "@playwright/test";
import { resolve, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));

// A tour of Frigate's UI on its e2e mock data, for Sloop's UI.md. Uses the
// installed Edge, so no browser download is needed.
export default defineConfig({
  testDir: ".",
  workers: 4,
  timeout: 120_000,
  reporter: [["list"]],
  use: { baseURL: "http://localhost:4173", channel: "msedge" },
  webServer: {
    command: "npx vite preview --port 4173",
    port: 4173,
    cwd: resolve(__dirname, "../.."),
    reuseExistingServer: true,
  },
  projects: [
    { name: "desktop", use: { ...devices["Desktop Chrome"], channel: "msedge", viewport: { width: 1440, height: 900 } } },
    { name: "mobile", use: { ...devices["Desktop Chrome"], channel: "msedge", viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, userAgent: "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1" } },
  ],
});
