import { useScheduleEditor } from "./useScheduleEditor";
import { ServiceTime } from "../../ServiceTime";
import { useState, type FormEvent } from "react";
import { Switch } from "@tasq/ui/switch";
import { Badge } from "@tasq/ui/badge";
import { Button } from "@tasq/ui/button";
import type { Task, ReplaceTask } from "../../../../lib/tasks";
import type { TaskLabels } from "../../../../lib/taskLabels";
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
  const [enabled, setEnabled] = useState(task?.enabled ?? false);
  const [owners, setOwners] = useState([project]);
  const selected = destinations?.filter(item => owners.includes(item.id)) ?? [];
  const empty = !!destinations && !selected.length;
  const [validation, setValidation] = useState("");
  const { zone, value, fields } = useScheduleEditor(project, text, task);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const name = String(data.get("name")).trim();
    const instruction = String(data.get("instruction"));
    if (!name || !instruction.trim()) return setValidation(text.required);
    if (locked || empty || !value) return;
    setValidation("");
    onSave({ name, instruction, enabled: !copying && enabled, ...value }, selected);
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
          }} /> <Badge variant="project" className={styles.project}>{label}</Badge>
        </label>)}
      </fieldset>}
      <label>{text.name}<input required name="name" defaultValue={task?.name} /></label>
      <label>{text.instruction}<textarea required rows={12} name="instruction" defaultValue={task?.instruction} /></label>
      <div className={styles.schedule}>
        {!copying && <label className={styles.toggle}>
          <Switch aria-label={text.enabled} checked={enabled} onChange={setEnabled} disabled={locked} />
          {text.enabled}
        </label>}
        {fields}
      </div>
      {validation && <div role="alert">{validation}</div>}
      {editing && task.state === "running" && <div>{text.busy}</div>}
      <footer>
        {editing && <Button variant="secondary" disabled={task.state === "running"} onClick={() => {
          if (window.confirm(text.warning.replace("{{name}}", () => task.name))) {
            setValidation("");
            onDelete?.();
          }
        }}>{text.delete}</Button>}
        <Button type="submit" disabled={empty || !value}>{copying ? text.copy : text.save}</Button>
      </footer>
    </fieldset>
  </form>;
}
