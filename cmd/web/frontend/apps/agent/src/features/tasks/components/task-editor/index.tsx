import { useState, type FormEvent } from "react";
import { Button } from "@tasq/ui/button";
import type { Task, ReplaceTask } from "../../../../lib/tasks";
import type { TaskLabels } from "../../../../lib/taskLabels";
import { displayTime, localInput, validCron } from "../../schedule";
import styles from "./index.module.css";

type Props = {
  task?: Task;
  text: TaskLabels;
  locked: boolean;
  onSave: (fields: ReplaceTask) => void;
  onDelete: () => void;
};

export function TaskEditor({ task, text, locked, onSave, onDelete }: Props) {
  const [repeat, setRepeat] = useState(task?.repeat ?? false);
  const [now, setNow] = useState(!task);
  const [validation, setValidation] = useState("");
  const original = task ? localInput(task.started_at) : "";

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const name = String(data.get("name")).trim();
    const instruction = String(data.get("instruction"));
    const cron = String(data.get("cron")).trim();
    if (!name || !instruction.trim()) return setValidation(text.required);
    if (repeat && !validCron(cron)) return setValidation(text.badCron);
    const date = new Date(String(data.get("start")));
    if (!now && !Number.isFinite(date.getTime())) return setValidation(text.invalid);
    setValidation("");
    onSave({
      name, instruction, enabled: data.has("enabled"), repeat,
      started_at: now ? new Date().toISOString() :
        task && date.getTime() === new Date(original).getTime() ? task.started_at : date.toISOString(),
      ...(repeat && { cron_formula: cron }),
    });
  }

  return <form onSubmit={submit} className={styles.editor}>
    <h2>{task?.name ?? text.create}</h2>
    {task && <div>{text[task.state]} · {text.next} {displayTime(task.scheduled_at)}</div>}
    <fieldset disabled={locked}>
      <label>{text.name}<input required name="name" defaultValue={task?.name} /></label>
      <label>{text.instruction}<textarea required rows={6} name="instruction" defaultValue={task?.instruction} /></label>
      <label><input type="checkbox" name="enabled" defaultChecked={task?.enabled ?? false} /> {text.enabled}</label>
      <label><input type="checkbox" checked={now} onChange={e => setNow(e.target.checked)} /> {text.now}</label>
      <label hidden={now}>{text.start}<input type="datetime-local" name="start" step="any"
        required={!now} disabled={now} defaultValue={original} /></label>
      <label><input type="checkbox" checked={repeat} onChange={e => setRepeat(e.target.checked)} /> {text.repeat}</label>
      <label hidden={!repeat}>{text.cron}<input name="cron" required={repeat} disabled={!repeat}
        placeholder="0 9 * * *" defaultValue={task?.cron_formula} /></label>
      {validation && <div role="alert">{validation}</div>}
      {task?.state === "running" && <div>{text.busy}</div>}
      <footer>
        {task && <Button variant="secondary" disabled={task.state === "running"} onClick={() => {
          if (window.confirm(text.warning.replace("{{name}}", () => task.name))) {
            setValidation("");
            onDelete();
          }
        }}>{text.delete}</Button>}
        <Button type="submit">{text.save}</Button>
      </footer>
    </fieldset>
  </form>;
}
