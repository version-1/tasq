import { expect, it } from "vitest";
import fc from "../../../../../test/property";
import { formula, readSchedule } from "./schedule";

it("round-trips recurring schedules without losing the selected frequency", () => {
  const schedule = fc.record({
    frequency: fc.constantFrom("hourly", "daily", "weekdays", "weekly", "monthly"),
    time: fc.tuple(fc.integer({ min: 0, max: 23 }), fc.integer({ min: 0, max: 59 }))
      .map(parts => parts.map(n => String(n).padStart(2, "0")).join(":")),
    weekday: fc.integer({ min: 0, max: 6 }).map(String),
    day: fc.integer({ min: 1, max: 31 }).map(String),
    custom: fc.constant(""),
  });
  fc.assert(fc.property(schedule, input => {
    const cron_formula = formula(input);
    const restored = readSchedule({ repeat: true, cron_formula });
    expect(restored.frequency).toBe(input.frequency);
    expect(formula(restored)).toBe(cron_formula);
  }));
});
