import { useState } from "react";
import { Button } from "@tasq/ui/button";
import { labels, type Language } from "../../../../lib/labels";
import { taskLabels } from "../../../../lib/taskLabels";
import type { TaskChanges } from "../../../../lib/tasks";
import { useScheduleEditor } from "./useScheduleEditor";
import styles from "./index.module.css";

type Props = {
  count: number;
  project: number;
  language: Language;
  locked: boolean;
  cancel: () => void;
  apply: (changes: TaskChanges) => void;
};

export function BulkEditor({ count, project, language, locked, cancel, apply }: Props) {
  const text = labels[language];
  const task = taskLabels[language];
  const [name, setName] = useState<string>();
  const [instruction, setInstruction] = useState<string>();
  const [enabled, setEnabled] = useState<boolean>();
  const [schedule, setSchedule] = useState(false);
  const { value, fields } = useScheduleEditor(schedule ? project : undefined, task);
  const selected = name !== undefined || instruction !== undefined || enabled !== undefined || schedule;
  const valid = selected && (name === undefined || name.trim()) &&
    (instruction === undefined || instruction.trim()) && (!schedule || value);

  return <form className={styles.editor} aria-label={text.bulkEdit} onSubmit={event => {
    event.preventDefault();
    if (!valid || locked || !count) return;
    apply({ name: name?.trim(), instruction, enabled, schedule: schedule ? value : undefined });
  }}>
    <h2>{text.bulkEdit} · {text.selected} {count}</h2>
    <fieldset disabled={locked}>
      <label><input type="checkbox" checked={name !== undefined}
        onChange={e => setName(e.target.checked ? "" : undefined)} /> {text.editName}</label>
      {name !== undefined && <label>{task.name}<input required value={name}
        onChange={e => setName(e.target.value)} /></label>}
      <label><input type="checkbox" checked={instruction !== undefined}
        onChange={e => setInstruction(e.target.checked ? "" : undefined)} /> {text.editInstruction}</label>
      {instruction !== undefined && <label>{task.instruction}<textarea required rows={5}
        value={instruction} onChange={e => setInstruction(e.target.value)} /></label>}
      <label><input type="checkbox" checked={schedule}
        onChange={e => setSchedule(e.target.checked)} /> {text.editSchedule}</label>
      {schedule && fields}
      <label><input type="checkbox" checked={enabled !== undefined}
        onChange={e => setEnabled(e.target.checked ? true : undefined)} /> {text.editEnabled}</label>
      {enabled !== undefined && <label>{task.enabled}
        <select value={String(enabled)} onChange={e => setEnabled(e.target.value === "true")}>
          <option value="true">{text.enabled}</option>
          <option value="false">{text.disabled}</option>
        </select>
      </label>}
      <footer>
        <Button variant="secondary" onClick={cancel}>{text.cancelEdit}</Button>
        <Button type="submit" disabled={!valid || !count}>{text.applyEdit}</Button>
      </footer>
    </fieldset>
  </form>;
}
