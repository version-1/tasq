import { expect, it } from "vitest";
import { taskLabels } from "../../lib/taskLabels";
import { scheduleLabel } from "./scheduleLabel";

it.each([
  ["15 * * * *", "毎時15分", "Hourly at :15"],
  ["00  09 * * *", "毎日 09:00", "Daily 09:00"],
  ["0 9 * * *", "毎日 09:00", "Daily 09:00"],
  ["5 13 * * 1-5", "平日 13:05", "Weekdays 13:05"],
  ["59 23 * * 0", "毎週日曜日 23:59", "Every Sun at 23:59"],
  ["0 0 31 * *", "毎月31日 00:00", "Day 31 of every month at 00:00"],
  ["*/15 * * * *", "15分ごと", "Every 15 minutes"],
  ["0 */2 * * *", "00:00から2時間ごと", "Every 2 hours from 00:00"],
  ["0 9 1 * 1,3", "1日 または 月, 水 · 09:00", "Day 1 or Mon, Wed · 09:00"],
  ["*/5 9-17 * * 1-5", "平日 · 9–17時台 · 5分ごと", "Weekdays · Hours 9–17 · Every 5 minutes"],
])("describes %s in both languages", (cron, ja, en) => {
  expect(scheduleLabel(cron, taskLabels.ja)).toBe(ja);
  expect(scheduleLabel(cron, taskLabels.en)).toBe(en);
});
