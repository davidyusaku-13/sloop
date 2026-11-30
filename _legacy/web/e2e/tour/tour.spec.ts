/**
 * Visits each page and state of Frigate's UI on the e2e mock data and saves
 * a screenshot of each, for Sloop's UI.md. Not a test: steps that fail are
 * logged and skipped.
 */
import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { test } from "../fixtures/frigate-test";
import type { Page } from "@playwright/test";
import { installRichData, useStillImages } from "./rich-data";

const OUT = process.env.TOUR_OUT ?? resolve(process.cwd(), "e2e/tour/out");

type Step = {
  name: string;
  path: string;
  // Runs after the page loaded, before the screenshot.
  act?: (page: Page) => Promise<void>;
  full?: boolean; // whole page instead of the viewport
  desktopOnly?: boolean;
};

const SETTINGS = [
  "uiSettings",
  "profiles", "cameraManagement", "globalDetect", "globalObjects", "globalMotion", "globalFfmpeg",
  "globalRecording", "globalSnapshots", "globalReview", "globalAudioEvents", "globalLivePlayback", "globalTimestampStyle",
  "cameraDetect", "cameraObjects", "cameraMotion", "motionTuner", "cameraFfmpeg", "cameraRecording", "cameraSnapshots",
  "masksAndZones", "cameraReview", "cameraAudioEvents", "cameraAudioTranscription", "cameraBirdseye", "cameraLivePlayback",
  "cameraNotifications", "cameraFaceRecognition", "cameraLpr", "cameraOnvif", "cameraMqttConfig", "cameraTimestampStyle",
  "integrationSemanticSearch", "integrationGenerativeAi", "integrationFaceRecognition", "integrationLpr",
  "integrationObjectClassification", "triggers", "integrationAudioTranscription",
  "systemGo2rtcStreams", "systemDetectorsAndModel", "systemDatabase", "systemMqtt", "systemBirdseye", "systemTls",
  "systemAuthentication", "systemNetworking", "systemProxy", "systemUi", "systemLogging",
  "systemEnvironmentVariables", "systemTelemetry",
  "users", "roles", "notifications", "frigateplus", "mediaSync", "regionGrid", "debug",
];

const click = (sel: (p: Page) => ReturnType<Page["locator"]>) => async (page: Page) => {
  await sel(page).first().click({ timeout: 5_000 });
  await page.waitForTimeout(800);
};

const STEPS: Step[] = [
  { name: "live-grid", path: "/" },
  { name: "live-grid-stills", path: "/",
    act: async (p) => { await useStillImages(p); await p.reload(); await p.waitForSelector("#pageRoot"); await p.waitForTimeout(2500); } },
  { name: "live-grid-context-menu", path: "/", desktopOnly: true,
    act: async (p) => { await p.locator("[data-camera='front_door']").first().click({ button: "right" }); await p.waitForTimeout(600); } },
  { name: "live-camera", path: "/#front_door" },
  { name: "live-camera-settings", path: "/#front_door",
    act: click((p) => p.locator("button:has(svg.lucide-settings), [aria-label*='ettings']").last()) },
  { name: "live-birdseye", path: "/#birdseye" },
  { name: "command-menu", path: "/", desktopOnly: true,
    act: async (p) => { await p.keyboard.press("Control+k"); await p.waitForTimeout(600); } },
  { name: "review-alerts", path: "/review" },
  { name: "review-detections", path: "/review", act: click((p) => p.getByLabel("Detections")) },
  { name: "review-motion", path: "/review", act: click((p) => p.getByRole("radio", { name: "Motion" })) },
  { name: "review-cameras-filter", path: "/review", act: click((p) => p.getByRole("button", { name: /cameras/i })) },
  { name: "review-calendar", path: "/review", act: click((p) => p.getByRole("button", { name: /24 hours|calendar|date/i })) },
  { name: "review-item", path: "/review", act: click((p) => p.locator(".review-item").first()) },
  { name: "review-item-url", path: "/review?id=review-0" },
  { name: "review-hover", path: "/review", desktopOnly: true,
    act: async (p) => { await p.locator(".review-item").nth(1).hover(); await p.waitForTimeout(1500); } },
  { name: "explore", path: "/explore" },
  { name: "explore-person", path: "/explore?labels=person" },
  { name: "explore-detail", path: "/explore?labels=person",
    act: click((p) => p.locator("#pageRoot img").first()) },
  { name: "explore-similar", path: "/explore?search_type=similarity&event_id=event-person-001" },
  { name: "explore-more-filters", path: "/explore", act: click((p) => p.getByLabel("More Filters")) },
  { name: "export", path: "/export" },
  { name: "system-general", path: "/system#general" },
  { name: "system-storage", path: "/system#storage" },
  { name: "system-cameras", path: "/system#cameras" },
  { name: "system-health", path: "/system#health" },
  { name: "config-editor", path: "/config" },
  { name: "logs", path: "/logs" },
  { name: "faces", path: "/faces" },
  { name: "classification", path: "/classification" },
  { name: "chat", path: "/chat" },
  { name: "replay", path: "/replay" },
  { name: "unauthorized", path: "/unauthorized" },
  ...SETTINGS.map((key) => ({ name: `settings-${key}`, path: `/settings?page=${key}${key.startsWith("camera") || ["masksAndZones", "motionTuner", "triggers", "debug"].includes(key) ? "&camera=front_door" : ""}`, desktopOnly: key !== "uiSettings" && key !== "masksAndZones" })),
  { name: "settings-mobile-menu", path: "/settings" },
];

test.describe.configure({ mode: "parallel" });

for (const step of STEPS) {
  test(step.name, async ({ frigateApp }, info) => {
    const project = info.project.name;
    if (step.desktopOnly && project !== "desktop") test.skip();
    const dir = resolve(OUT, project);
    mkdirSync(dir, { recursive: true });
    const page = frigateApp.page;
    await installRichData(page);
    let note = "";
    try {
      await frigateApp.goto(step.path);
    } catch (e) {
      note += `goto: ${String(e).split("\n")[0]}\n`;
    }
    await page.waitForTimeout(step.name.startsWith("settings-") ? 3000 : 1500); // let lazy views, forms and charts settle
    if (step.act) {
      try {
        await step.act(page);
      } catch (e) {
        note += `act: ${String(e).split("\n")[0]}\n`;
      }
    }
    await page.screenshot({ path: resolve(dir, `${step.name}.jpg`), type: "jpeg", quality: 70, fullPage: step.full });
    // The visible text, so UI.md can name what's on the page.
    const text = await page.locator("body").innerText().catch(() => "");
    writeFileSync(resolve(dir, `${step.name}.txt`), `${note}URL: ${page.url()}\n\n${text}`);
  });
}
