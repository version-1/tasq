import { useStartTime } from "../../useStartTime";
import { useState } from "react";
import { Switch } from "@tasq/ui/switch";
import styles from "./index.module.css";
import { Button } from "@tasq/ui/button";
import type { Task, ReplaceTask } from "../../../../lib/tasks";
import type { TaskLabels } from "../../../../lib/taskLabels";
import { displayTime, formula, readSchedule } from "../../schedule";
import { usePreview } from "../../usePreview";
import { scheduleLabel } from "../../scheduleLabel";
import { ScheduleFields } from "./ScheduleFields";

export function useScheduleEditor(project: number | undefined, text: TaskLabels, task?: Task) {
  const [schedule, setSchedule] = useState(() => readSchedule(task));
  const [now, setNow] = useState(!task);
  const [input, setInput] = useState<string>();
  const { clock, zone, instant, start, timeZone, invalidStart, failure: startFailure } =
    useStartTime(project, task?.started_at, now, input);
  const cron = formula(schedule);
  const invalidCron = cron !== undefined && !cron.trim();
  const unchanged = now === !task && instant === task?.started_at && cron === undefined;
  const active = zone && (now || instant) && !invalidCron;
  const changed = usePreview(active && !unchanged ? project : undefined, instant, cron);
  const preview = unchanged ? clock : changed;
  const failure = startFailure ?? preview;
  const error = failure.error ?? (zone && invalidStart ? "invalid" : invalidCron ? "badCron" : undefined);
  const ready = active && preview.data;

  const value: Pick<ReplaceTask, "started_at" | "repeat" | "cron_formula"> | undefined =
    ready ? {
      started_at: instant ?? ready.started_at, repeat: cron !== undefined,
      ...(cron !== undefined && { cron_formula: cron }),
    } : undefined;

  return {
    zone, value,
    fields: <>
      <label className={styles.toggle}>
        <Switch aria-label={text.now} checked={now} onChange={setNow} />
        {text.now}
      </label>
      <div>{text.zone} · {timeZone ?? "…"}</div>
      {!now && <label>{text.start}<input type="datetime-local" step="any" required
        disabled={!zone} value={start} onChange={e => setInput(e.target.value)} /></label>}
      {cron && ready && <strong>{scheduleLabel(cron, text)}</strong>}
      <ScheduleFields value={schedule} change={setSchedule} text={text} />
      {error ? <div role="alert">{text[error]}
        {error === "failed" && <Button variant="secondary"
          onClick={failure.retry}>{text.retry}</Button>}
      </div> : <output>{text.preview} · {ready ? displayTime(ready.scheduled_at, ready) : "…"}</output>}
    </>,
  };
}
