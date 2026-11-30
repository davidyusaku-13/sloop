/**
 * Richer mock data for the UI tour: reviews and events from the last hours
 * with epoch times (the stock mocks use ISO strings and June dates, which
 * render as "Invalid Time" and fall outside "Last 24 Hours"), and real
 * pictures cropped from Frigate's own documentation screenshots.
 */
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import type { Page, Route } from "@playwright/test";

const MEDIA = resolve(process.cwd(), "e2e/tour/media");
const img = (name: string) => readFileSync(resolve(MEDIA, name));

const CAMERAS = ["front_door", "backyard", "garage"];
const THUMBS = [2, 3, 4, 5, 6, 7, 8, 9].map((n) => img(`thumb${n}.jpg`));
const LATEST: Record<string, Buffer> = Object.fromEntries(CAMERAS.map((c) => [c, img(`${c}.jpg`)]));

const hash = (s: string) => [...s].reduce((h, c) => (h * 31 + c.charCodeAt(0)) >>> 0, 7);
const thumbFor = (key: string) => THUMBS[hash(key) % THUMBS.length];

const now = Date.now() / 1000;
const LABELS = ["person", "person", "car", "person", "dog", "person", "car"];
const ZONES: Record<string, string[]> = { front_door: ["front_yard"], backyard: ["driveway"], garage: [] };

export const reviews = Array.from({ length: 16 }, (_, i) => {
  const camera = CAMERAS[i % 3];
  const start = now - 600 - i * 1900;
  const label = LABELS[i % LABELS.length];
  const alert = label === "person" && i % 2 === 0;
  return {
    id: `review-${i}`,
    camera,
    start_time: start,
    end_time: start + 20 + (i % 4) * 15,
    has_been_reviewed: i > 9,
    severity: alert ? "alert" : "detection",
    thumb_path: `/media/frigate/clips/review/thumb-${camera}-review-${i}.webp`,
    data: {
      audio: [], detections: [`event-${i}`], objects: label === "car" && i % 3 === 0 ? ["car", "person"] : [label],
      sub_labels: [], significant_motion_areas: [], zones: alert ? ZONES[camera] : [],
    },
  };
});

export const events = reviews.map((r, i) => ({
  id: `event-${i}`,
  label: r.data.objects[0],
  sub_label: null,
  camera: r.camera,
  start_time: r.start_time,
  end_time: r.end_time,
  false_positive: false,
  zones: r.data.zones,
  thumbnail: null,
  has_clip: true,
  has_snapshot: true,
  retain_indefinitely: false,
  plus_id: null,
  model_hash: "abc",
  detector_type: "cpu",
  model_type: "ssd",
  data: {
    top_score: 0.7 + (i % 5) * 0.05, score: 0.7 + (i % 5) * 0.05,
    region: [0.1, 0.1, 0.6, 0.8], box: [0.3, 0.2, 0.25, 0.6], area: 0.15, ratio: 0.5,
    type: "object", description: null, average_estimated_speed: 0, velocity_angle: 0,
    path_data: [[[0.35, 0.8], r.start_time], [[0.45, 0.78], r.start_time + 5]],
  },
}));

function summary() {
  const day = new Date().toISOString().slice(0, 10);
  const alerts = reviews.filter((r) => r.severity === "alert");
  const dets = reviews.filter((r) => r.severity === "detection");
  const counts = {
    reviewed_alert: alerts.filter((r) => r.has_been_reviewed).length,
    reviewed_detection: dets.filter((r) => r.has_been_reviewed).length,
    total_alert: alerts.length,
    total_detection: dets.length,
  };
  return { last24Hours: counts, [day]: { day, ...counts } };
}

const isImage = (url: string) => /\.(jpg|jpeg|webp|png|gif|mp4|m3u8)(\?|$)/.test(url) || /\/(clip|snapshot|thumbnail)/.test(url);
const jpeg = (route: Route, body: Buffer) => route.fulfill({ contentType: "image/jpeg", body });

/** Installs the richer data. Call after the stock mocks, before goto(). */
const SCHEMA = JSON.parse(readFileSync(resolve(process.cwd(), "e2e/fixtures/mock-data/config-schema.json"), "utf-8"));

export async function installRichData(page: Page) {
  // The settings forms are built from the config's JSON schema.
  await page.route("**/api/config/schema.json", (r) => r.fulfill({ json: SCHEMA }));
  await page.route("**/api/config/raw_paths", (r) => r.fulfill({ json: {} }));
  await page.route(/\/api\/review\/summary/, (r) => r.fulfill({ json: summary() }));
  await page.route(/\/api\/review(\?|$)/, (r) => r.fulfill({ json: reviews }));
  await page.route(/\/api\/events/, (route) => {
    const url = route.request().url();
    if (isImage(url)) return route.fallback();
    const m = url.match(/\/api\/events\/([^/?]+)(\?|$)/);
    if (m && !["explore", "search", "summary"].includes(m[1])) {
      return route.fulfill({ json: events.find((e) => e.id === m[1]) ?? events[0] });
    }
    return route.fulfill({ json: events });
  });
  await page.route("**/api/labels**", (r) => r.fulfill({ json: ["car", "dog", "person"] }));
  // Pictures: each camera's latest frame, and a thumbnail per review/event.
  await page.route(/\/api\/([a-z_]+)\/latest\.(jpg|webp)/, (route) => {
    const cam = route.request().url().match(/\/api\/([a-z_]+)\/latest/)![1];
    return jpeg(route, LATEST[cam] ?? LATEST.backyard);
  });
  await page.route("**/clips/**", (route) => jpeg(route, thumbFor(route.request().url())));
  await page.route(/\/api\/events\/[^/]+\/(thumbnail|snapshot)/, (route) => jpeg(route, thumbFor(route.request().url())));
  await page.route(/\/api\/review\/[^/]+\/preview/, (route) => jpeg(route, thumbFor(route.request().url())));
}

/** Turns off live video in the grid, so cameras show still pictures. */
export async function useStillImages(page: Page) {
  await page.evaluate(
    () =>
      new Promise<void>((done) => {
        const req = indexedDB.open("keyval-store");
        req.onupgradeneeded = () => req.result.createObjectStore("keyval");
        req.onsuccess = () => {
          const tx = req.result.transaction("keyval", "readwrite");
          for (const k of ["autoLiveView", "autoLiveView:admin"]) tx.objectStore("keyval").put(false, k);
          tx.oncomplete = () => done();
        };
      }),
  );
}
