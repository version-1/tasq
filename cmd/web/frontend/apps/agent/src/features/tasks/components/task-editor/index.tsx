import { useStartTime } from "../../useStartTime";
import { ServiceTime } from "../../ServiceTime";
import { useState, type FormEvent } from "react";
import { Button } from "@tasq/ui/button";
import type { Task, ReplaceTask } from "../../../../lib/tasks";
import type { TaskLabels } from "../../../../lib/taskLabels";
import { displayTime, formula, readSchedule } from "../../schedule";
import { usePreview } from "../../usePreview";
import { ScheduleFields } from "./ScheduleFields";
import styles from "./index.module.css";

export type Destination = { id: number; label: string };

type Props = {
  destinations?: Destination[];
  project: number;
  task?: Task;
  text: TaskLabels;
  locked: boolean;
  onSave: (fields: ReplaceTask, selected: Destination[]) => void;
  onDelete?: () => void;
};

export function TaskEditor({ project, task, destinations, text, locked, onSave, onDelete }: Props) {
  const copying = !!task && !!destinations;
  const editing = !!task && !destinations;
  const [owners, setOwners] = useState([project]);
  const selected = destinations?.filter(item => owners.includes(item.id)) ?? [];
  const empty = !!destinations && !selected.length;
  const [schedule, setSchedule] = useState(() => readSchedule(task));
  const [now, setNow] = useState(!task);
  const [input, setInput] = useState<string>();
  const [validation, setValidation] = useState("");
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

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const name = String(data.get("name")).trim();
    const instruction = String(data.get("instruction"));
    if (!name || !instruction.trim()) return setValidation(text.required);
    if (locked || empty || !ready) return;
    setValidation("");
    onSave({
      name, instruction, enabled: !copying && data.has("enabled"), repeat: cron !== undefined,
      started_at: instant ?? ready.started_at,
      ...(cron !== undefined && { cron_formula: cron }),
    }, selected);
  }

  return <form onSubmit={submit} className={styles.editor}>
    <h2>{copying ? text.copy : task?.name ?? text.create}</h2>
    {editing && <div>{text[task.state]} · {text.next} <ServiceTime project={project} instant={task.scheduled_at} zone={zone} /></div>}
    {copying && <div>{text.copyHint}</div>}
    <fieldset disabled={locked}>
      {destinations && <fieldset className={styles.destinations}>
        <legend>{text.destinations}</legend>
        {destinations.map(({ id, label }) => <label key={id}>
          <input type="checkbox" checked={owners.includes(id)} onChange={event => {
            setOwners(event.target.checked ? [...owners, id] : owners.filter(value => value !== id));
          }} /> {label}
        </label>)}
      </fieldset>}
      <label>{text.name}<input required name="name" defaultValue={task?.name} /></label>
      <label>{text.instruction}<textarea required rows={6} name="instruction" defaultValue={task?.instruction} /></label>
      {!copying && <label><input type="checkbox" name="enabled" defaultChecked={task?.enabled ?? false} /> {text.enabled}</label>}
      <label><input type="checkbox" checked={now} onChange={e => setNow(e.target.checked)} /> {text.now}</label>
      <div>{text.zone} · {timeZone ?? "…"}</div>
      {!now && <label>{text.start}<input type="datetime-local" step="any" required
        disabled={!zone} value={start} onChange={e => setInput(e.target.value)} /></label>}
      <ScheduleFields value={schedule} change={setSchedule} text={text} />
      {error ? <div role="alert">{text[error]}
        {error === "failed" && <Button variant="secondary"
          onClick={failure.retry}>{text.retry}</Button>}
      </div> : <output>{text.preview} · {ready ? displayTime(ready.scheduled_at, ready) : "…"}</output>}
      {validation && <div role="alert">{validation}</div>}
      {editing && task.state === "running" && <div>{text.busy}</div>}
      <footer>
        {editing && <Button variant="secondary" disabled={task.state === "running"} onClick={() => {
          if (window.confirm(text.warning.replace("{{name}}", () => task.name))) {
            setValidation("");
            onDelete?.();
          }
        }}>{text.delete}</Button>}
        <Button type="submit" disabled={empty || !ready}>{copying ? text.copy : text.save}</Button>
      </footer>
    </fieldset>
  </form>;
}
