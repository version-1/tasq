import { useScheduleEditor } from "./useScheduleEditor";
import { ServiceTime } from "../../ServiceTime";
import { useState, type FormEvent } from "react";
import { Button } from "@tasq/ui/button";
import type { Task, ReplaceTask } from "../../../../lib/tasks";
import type { TaskLabels } from "../../../../lib/taskLabels";
import styles from "./index.module.css";

type Props = {
  project: number;
  task?: Task;
  text: TaskLabels;
  locked: boolean;
  onSave: (fields: ReplaceTask) => void;
  onDelete: () => void;
};

export function TaskEditor({ project, task, text, locked, onSave, onDelete }: Props) {
  const [validation, setValidation] = useState("");
  const { zone, value, fields } = useScheduleEditor(project, text, task);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const name = String(data.get("name")).trim();
    const instruction = String(data.get("instruction"));
    if (!name || !instruction.trim()) return setValidation(text.required);
    if (!value) return;
    setValidation("");
    onSave({ name, instruction, enabled: data.has("enabled"), ...value });
  }

  return <form onSubmit={submit} className={styles.editor}>
    <h2>{task?.name ?? text.create}</h2>
    {task && <div>{text[task.state]} · {text.next} <ServiceTime project={project} instant={task.scheduled_at} zone={zone} /></div>}
    <fieldset disabled={locked}>
      <label>{text.name}<input required name="name" defaultValue={task?.name} /></label>
      <label>{text.instruction}<textarea required rows={6} name="instruction" defaultValue={task?.instruction} /></label>
      <label><input type="checkbox" name="enabled" defaultChecked={task?.enabled ?? false} /> {text.enabled}</label>
      {fields}
      {validation && <div role="alert">{validation}</div>}
      {task?.state === "running" && <div>{text.busy}</div>}
      <footer>
        {task && <Button variant="secondary" disabled={task.state === "running"} onClick={() => {
          if (window.confirm(text.warning.replace("{{name}}", () => task.name))) {
            setValidation("");
            onDelete();
          }
        }}>{text.delete}</Button>}
        <Button type="submit" disabled={!value}>{text.save}</Button>
      </footer>
    </fieldset>
  </form>;
}
