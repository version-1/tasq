import { Link, Navigate, useLocation } from "react-router-dom";
import { Button } from "@tasq/ui/button";
import type { TaskLabels } from "../../lib/taskLabels";
import { saveTask, type ReplaceTask, type Task } from "../../lib/tasks";
import { TaskEditor, type Destination } from "./components/task-editor";
import { useTaskOperations } from "./useTaskOperations";

type Props = {
  project: number;
  destinations: Destination[];
  source?: Task;
  text: TaskLabels;
  onChange: () => void;
  onBack: () => void;
};

export function CreateTasks({ project, destinations, source, text, onChange, onBack }: Props) {
  const { state } = useLocation();
  const { submit, pending, results, retryFailed } = useTaskOperations(onChange);

  function create(fields: ReplaceTask, selected: Destination[]) {
    if (results.length) return;
    void submit(selected.map(({ id, label }) => ({
      key: String(id), label, action: "create",
      run: async () => (await saveTask(id, undefined, fields)).id,
    })));
  }

  const [first] = results;
  if (results.length === 1 && first.createdId) {
    return <Navigate replace to={`/projects/${first.key}/tasks/${first.createdId}`} state={state} />;
  }

  const failed = new Set(results.filter(item => item.error && item.error !== "unknown").map(item => item.key));
  return <>
    {source && <Button variant="secondary" disabled={pending} onClick={onBack}>{text.cancelCopy}</Button>}
    <TaskEditor project={project} destinations={destinations} task={source} text={text}
      locked={pending || results.length > 0} onSave={create} />
    {pending && <p role="status">{text.loading}</p>}
    {!!results.length && <div aria-live="polite">
      <ul>{results.map(({ key, label, error, createdId }) => <li key={key}>
        {error ? <><Link to={`/?project=${key}`}>{label}</Link> — {text[error]}</>
          : <Link to={`/projects/${key}/tasks/${createdId}`}>{label} — {text.createdTask} #{createdId}</Link>}
      </li>)}</ul>
      {!!failed.size && <Button disabled={pending} onClick={() => retryFailed(failed)}>
        {text.retryCreate} ({failed.size})
      </Button>}
    </div>}
  </>;
}
