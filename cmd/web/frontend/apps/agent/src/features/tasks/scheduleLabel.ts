import type { TaskLabels } from "../../lib/taskLabels";
import { readSchedule } from "./schedule";

export function scheduleLabel(cron: string | null | undefined, text: TaskLabels) {
  if (!cron) return text.repeat;
  // Normalize only the display copy so padded fields also match editor presets.
  const normalized = cron.trim().replace(/ +/g, " ").replace(/\b0(\d)\b/g, "$1");
  const { frequency, time, weekday, day } = readSchedule({ repeat: true, cron_formula: normalized });
  const ja = text.locale === "ja";
  switch (frequency) {
    case "hourly":
      return ja ? `毎時${time.slice(3)}分` : `Hourly at :${time.slice(3)}`;
    case "daily":
    case "weekdays":
      return `${text[frequency]} ${time}`;
    case "weekly":
      return ja ? `毎週${text.days[+weekday]}曜日 ${time}` : `Every ${text.days[+weekday]} at ${time}`;
    case "monthly":
      return ja ? `毎月${day}日 ${time}` : `Day ${day} of every month at ${time}`;
    default:
      return customLabel(normalized, text);
  }
}

// Render numeric lists, ranges and steps without changing the stored expression.
function field(spec: string, min: number, max: number, names?: string[]) {
  const name = (value: string) => names?.[+value] ?? value;
  return spec.split(",").map(item => {
    const [range, step] = item.split("/");
    if (!step && range !== "*") return range.split("-").map(name).join("–");
    const [start, end = max] = range === "*" ? [min, max] : range.split("-").map(Number);
    const values = [];
    for (let n = start; n <= Math.min(end, max); n += Number(step) || 1) {
      values.push(name(String(n)));
    }
    return values.join(", ");
  }).join(", ");
}

function customLabel(cron: string, text: TaskLabels) {
  const ja = text.locale === "ja";
  const parts = cron.split(/ +/);
  if (parts.length !== 5 || parts.some(p => !/^[\d*,/-]+$/.test(p))) return text.repeat;
  const [minute, hour, day, month, weekday] = parts.map(spec =>
    spec.split(",").some(term => term === "*" || term === "*/1") ? "*" : spec);
  const date = [];
  if (month !== "*") date.push(ja ? `${field(month, 1, 12)}月` : `Month ${field(month, 1, 12)}`);
  // Agent matches either field when both day and weekday are restricted.
  const days = [];
  if (day !== "*") days.push(ja ? `${field(day, 1, 31)}日` : `Day ${field(day, 1, 31)}`);
  if (weekday !== "*") days.push(weekday === "1-5" ? text.weekdays : field(weekday, 0, 6, text.days));
  if (days.length) date.push(days.join(ja ? " または " : " or "));

  if (/^\d+$/.test(hour) && /^\d+$/.test(minute)) {
    date.push(hour.padStart(2, "0") + ":" + minute.padStart(2, "0"));
  } else {
    const hours = /^\*\/(\d+)$/.exec(hour)?.[1];
    if (hours && +hours < 24 && 24 % +hours === 0 && /^\d+$/.test(minute)) {
      const mm = minute.padStart(2, "0");
      date.push(ja ? `00:${mm}から${hours}時間ごと` : `Every ${hours} hours from 00:${mm}`);
      return date.join(" · ");
    }
    if (hour !== "*") date.push(ja ? `${field(hour, 0, 23)}時台` : `Hours ${field(hour, 0, 23)}`);
    const step = /^\*\/(\d+)$/.exec(minute)?.[1];
    if (minute === "*" || step === "1") date.push(ja ? "毎分" : "Every minute");
    else if (step && 60 % +step === 0) date.push(ja ? `${step}分ごと` : `Every ${step} minutes`);
    else date.push(ja ? `毎時${field(minute, 0, 59)}分` : `Minutes ${field(minute, 0, 59)} past the hour`);
  }
  return date.join(" · ");
}
