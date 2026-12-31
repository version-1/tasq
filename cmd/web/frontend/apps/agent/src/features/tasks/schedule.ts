import type { SchedulePreview, Task } from "../../lib/generated/agent";

export const frequencies = ["once", "hourly", "daily", "weekdays", "weekly", "monthly", "custom"] as const;
export type Frequency = typeof frequencies[number];
export type Schedule = {
  frequency: Frequency;
  time: string;
  weekday: string;
  day: string;
  custom: string;
};

export function formula({ frequency, time, weekday, day, custom }: Schedule) {
  if (frequency === "once") return undefined;
  if (frequency === "custom") return custom;
  if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(time)) return "";
  const [hour, minute] = time.split(":").map(Number);
  switch (frequency) {
    case "hourly": return `${minute} * * * *`;
    case "daily": return `${minute} ${hour} * * *`;
    case "weekdays": return `${minute} ${hour} * * 1-5`;
    case "weekly": return `${minute} ${hour} * * ${weekday}`;
    case "monthly": return `${minute} ${hour} ${day} * *`;
  }
}

// Only promote expressions that round-trip exactly.
export function readSchedule(task?: Pick<Task, "repeat" | "cron_formula">): Schedule {
  const custom = task?.cron_formula ?? "";
  const draft: Schedule = {
    frequency: task?.repeat ? "custom" : "once", time: "09:00", day: "1", weekday: "1", custom,
  };
  const [minute, hour, day, , weekday] = custom.split(" ");
  if (!task?.repeat || !hour) return draft;
  const time = (hour === "*" ? "09" : hour.padStart(2, "0")) + ":" + minute.padStart(2, "0");
  for (const frequency of frequencies) {
    if (frequency === "custom") break;
    const candidate = { ...draft, frequency, time,
      day: /^([1-9]|[12]\d|3[01])$/.test(day) ? day : "1",
      weekday: /^[0-6]$/.test(weekday) ? weekday : "1" };
    if (formula(candidate) === custom) return candidate;
  }
  return draft;
}

export type Zone = Pick<SchedulePreview, "time_zone" | "utc_offset_seconds">;

export function needsOffset(zone: Zone) {
  return !zone.time_zone.includes("/") && zone.time_zone !== "UTC";
}

function offsetAt(timestamp: number, zone: Zone) {
  // Go Local may report an abbreviation that Intl interprets as another zone.
  if (!zone.time_zone.includes("/")) return zone.utc_offset_seconds;
  try {
    const parts = new Intl.DateTimeFormat("en-US", {
      timeZone: zone.time_zone, timeZoneName: "longOffset",
    }).formatToParts(timestamp);
    const name = parts.find(part => part.type === "timeZoneName")?.value;
    if (name === "GMT") return 0;
    const match = /^GMT([+-])(\d\d):(\d\d)$/.exec(name ?? "");
    if (match) return (match[1] === "-" ? -1 : 1) * (+match[2] * 3600 + +match[3] * 60);
  } catch {
    // The browser may lack the service's timezone database entry.
  }
  return zone.utc_offset_seconds;
}

export function localInput(instant: string, zone: Zone) {
  const timestamp = Date.parse(instant);
  return new Date(timestamp + offsetAt(timestamp, zone) * 1000).toISOString().slice(0, 23);
}

export function toInstant(input: string, zone: Zone, original?: string) {
  if (!input) return;
  const wall = Date.parse(input + "Z");
  if (!Number.isFinite(wall)) return;
  if (original && Date.parse(localInput(original, zone) + "Z") === wall) return original;
  // Check both sides of a transition. A DST gap has no matching instant.
  for (const sample of [wall - 86400000, wall + 86400000]) {
    const instant = new Date(wall - offsetAt(sample, zone) * 1000).toISOString();
    if (Date.parse(localInput(instant, zone) + "Z") === wall) return instant;
  }
}

export function displayTime(instant: string | null, zone?: Zone) {
  if (!instant) return "—";
  if (!zone) return "…";
  return localInput(instant, zone).slice(0, 19).replace("T", " ") + " " + zone.time_zone;
}
