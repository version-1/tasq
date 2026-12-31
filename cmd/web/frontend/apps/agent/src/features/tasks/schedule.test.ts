import { expect, it } from "vitest";
import { displayTime, formula, localInput, readSchedule, toInstant } from "./schedule";

it.each([
  ["hourly", "15 * * * *"],
  ["daily", "0 9 * * *"],
  ["weekdays", "5 13 * * 1-5"],
  ["weekly", "59 23 * * 0"],
  ["monthly", "0 0 31 * *"],
  ["custom", "0,15,30 9-17 * * 1-5"],
  ["custom", "*/15 * * * *"],
  ["custom", "0 9 1 1 *"],
  ["custom", "0  9 * * *"],
  ["custom", "0 9 * * 1,3"],
])("round trips %s setting %s", (frequency, cron_formula) => {
  const draft = readSchedule({ repeat: true, cron_formula });
  expect(draft.frequency).toBe(frequency);
  expect(formula(draft)).toBe(cron_formula);
});

it("omits stale Cron for one-off tasks and rejects an empty time", () => {
  const draft = readSchedule({ repeat: false, cron_formula: "0 9 * * *" });
  expect(formula(draft)).toBeUndefined();
  expect(formula({ ...draft, frequency: "daily", time: "" })).toBe("");
});

it.each([
  ["Asia/Tokyo", 32400, "2027-01-01T01:15"],
  ["America/New_York", -14400, "2026-12-31T11:15"],
  ["NPT", 20700, "2026-12-31T22:00"],
  ["CST", 28800, "2027-01-01T00:15"],
  ["UTC", 0, "2026-12-31T16:15"],
] as const)("uses service time in %s", (time_zone, utc_offset_seconds, wall) => {
  const zone = { time_zone, utc_offset_seconds };
  const instant = "2026-12-31T16:15:00.000Z";
  expect(toInstant(wall, zone)).toBe(instant);
  expect(localInput(instant, zone)).toBe(wall + ":00.000");
  expect(displayTime(instant, zone)).toBe(wall.replace("T", " ") + ":00 " + time_zone);
});

it("rejects DST gaps and keeps the exact saved occurrence of a repeated minute", () => {
  const zone = { time_zone: "America/New_York", utc_offset_seconds: -18000 };
  expect(toInstant("2026-03-08T02:30", zone)).toBeUndefined();
  expect(toInstant("2026-11-01T01:30", zone)).toBe("2026-11-01T05:30:00.000Z");
  const original = "2026-11-01T01:30:00.123456-05:00";
  expect(toInstant("2026-11-01T01:30:00.123", zone, original)).toBe(original);
});
