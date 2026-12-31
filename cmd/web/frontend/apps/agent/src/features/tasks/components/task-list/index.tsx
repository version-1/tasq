import { scheduleLabel } from "../../scheduleLabel";
import { Switch } from "@tasq/ui/switch";
import { BulkEditor } from "../task-editor/BulkEditor";
import { updateTask, type TaskChanges } from "../../../../lib/tasks";
import { OperationResults } from "../../OperationResults";
import type { TaskOperations } from "../../useTaskOperations";
import { useLayoutEffect, useState, type RefObject } from "react";
import { usePreview } from "../../usePreview";
import { ServiceTime } from "../../ServiceTime";
import { taskLabels } from "../../../../lib/taskLabels";
import { Link, useLocation, useSearchParams } from "react-router-dom";
import { Button } from "@tasq/ui/button";
import { Badge } from "@tasq/ui/badge";
import { Table, TableCell, TableHeadCell } from "@tasq/ui/table";
import { TaskOverviewState, type TaskOverview } from "../../../../lib/generated/agent";
import { labels, type Language } from "../../../../lib/labels";
import styles from "./index.module.css";

const states = ["enabled", "disabled", ...Object.values(TaskOverviewState), "never"] as const;
type State = typeof states[number];

function isActive(task: TaskOverview) {
  return task.state === "running" || task.state === "queued";
}

function matches(task: TaskOverview, state?: State) {
  switch (state) {
    case undefined: return true;
    case "enabled": return task.enabled;
    case "disabled": return !task.enabled;
    case "never": return !task.latest_result && !isActive(task);
    default: return task.state === state;
  }
}

function taskKey(task: TaskOverview) {
  return `${task.project.id}/${task.id}`;
}

function taskLabel(task: TaskOverview) {
  return `${task.project.key} / ${task.name} #${task.id}`;
}

type Props = {
  operations: TaskOperations;
  tasks: TaskOverview[];
  language: Language;
  scroll: RefObject<{ url: string; y: number } | null>;
};

export function TaskList({ tasks, language, scroll, operations }: Props) {
  const text = labels[language];
  const { search } = useLocation();
  const [params, setParams] = useSearchParams();
  const query = params.get("q") ?? "";
  const state = states.find(value => value === params.get("state"));
  const needle = query.trim().toLowerCase();
  const rows = tasks.filter(task => matches(task, state) && task.name.toLowerCase().includes(needle));
  const [selection, setSelection] = useState(new Set<string>());
  const [editing, setEditing] = useState(false);
  useLayoutEffect(() => {
    setSelection(new Set());
    setEditing(false);
  }, [search]);
  const visible = new Set(rows.map(taskKey));
  const selected = rows.filter(task => selection.has(taskKey(task)));
  const { pending } = operations;
  useLayoutEffect(() => {
    if (!selected.length) setEditing(false);
  }, [selected.length]);

  function apply(targets: TaskOverview[], changes: TaskChanges, action: "enable" | "disable" | "save") {
    if (pending || !targets.length) return;
    setSelection(new Set());
    setEditing(false);
    void operations.submit(targets.map(task => ({
      key: taskKey(task),
      label: taskLabel(task),
      action,
      run: () => updateTask(task.project.id, task.id, changes),
    })));
  }

  const clock = usePreview(tasks[0]?.project.id);


  function update(key: string, value: string) {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    setParams(next, { replace: true });
  }

  useLayoutEffect(() => {
    const saved = scroll.current;
    if (saved?.url === search) window.scrollTo(0, saved.y);
    scroll.current = null;
  }, [scroll, search]);

  return (
    <section className={styles.content}>
      <div className={styles.filters}>
        <input type="search" aria-label={text.search} placeholder={text.search}
          value={query} onChange={event => update("q", event.target.value)} />
        <select aria-label={text.state} value={state ?? ""}
          onChange={event => update("state", event.target.value)}>
          <option value="">{text.all}</option>
          {states.map(key => <option key={key} value={key}>{text[key]}</option>)}
        </select>
        <span>{text.selected} {selected.length}</span>
        {[true, false].map(enabled => <Button key={String(enabled)} size="compact"
          variant="secondary" disabled={pending || editing || !selected.length}
          onClick={() => apply(selected, { enabled }, enabled ? "enable" : "disable")}>{enabled ? text.enable : text.disable}</Button>)}
        <Button size="compact" variant="secondary" disabled={pending || !selected.length}
          aria-expanded={editing && !!selected.length} onClick={() => setEditing(!editing)}>{text.bulkEdit}</Button>
      </div>
      {editing && selected.length > 0 && <BulkEditor language={language} project={selected[0].project.id}
        count={selected.length} locked={pending} cancel={() => setEditing(false)}
        apply={changes => apply(selected, changes, "save")} />}
      <OperationResults operations={operations} visible={visible} language={language} />
      {clock.error && <div role="alert">{taskLabels[language].failed}
        <Button variant="secondary" onClick={clock.retry}>{taskLabels[language].retry}</Button>
      </div>}
      {!rows.length ? <p role="status">{tasks.length ? text.noMatch : text.empty}</p> :
        <Table className={styles.table} aria-label={text.home}>
          <thead><tr>
            <TableHeadCell scope="col">
              <input type="checkbox" aria-label={text.selectAll} disabled={pending}
                checked={selected.length === rows.length}
                ref={node => { if (node) node.indeterminate = selected.length > 0 && selected.length < rows.length; }}
                onChange={event => setSelection(event.target.checked ? visible : new Set())} />
            </TableHeadCell>
            {[text.task, text.project, text.schedule, text.latest, text.next, text.enabled].map(label =>
              <TableHeadCell scope="col" key={label}>{label}</TableHeadCell>)}
          </tr></thead>
          <tbody>{rows.map(task => {
            const time = (instant: string) =>
              <ServiceTime project={task.project.id} instant={instant} zone={clock.data} />;
            const active = isActive(task);
            const result = task.latest_result;
            const path = `/projects/${task.project.id}/tasks/${task.id}`;
            return <tr key={path}>
              <TableCell>
                <input type="checkbox" disabled={pending} aria-label={text.select + " " + taskLabel(task)}
                  checked={selection.has(taskKey(task))} onChange={event => {
                    const next = new Set(selection);
                    if (event.target.checked) next.add(taskKey(task));
                    else next.delete(taskKey(task));
                    setSelection(next);
                  }} />
              </TableCell>
              <TableCell>
                <Link to={path} state={{ listSearch: search }}
                  onClick={() => { scroll.current = { url: search, y: window.scrollY }; }}>
                  {task.name}
                </Link>
                <div><Badge variant={active ? "status-in-progress" : "status-muted"}>
                  {text[task.state]}
                </Badge></div>
              </TableCell>
              <TableCell><Badge variant="project" className={styles.project}>{task.project.name}</Badge><small>{task.project.key}</small></TableCell>
              <TableCell>{task.repeat ? <span className={styles.schedule}>{scheduleLabel(task.cron_formula, taskLabels[language])}</span> :
                <>{text.once}<small>{time(task.started_at)}</small></>}</TableCell>
              <TableCell>{result ? <>
                {text[result.status]}<small>{time(result.finished_at)}</small>
              </> : active ? text.pending : text.never}</TableCell>
              <TableCell>{task.scheduled_at ? time(task.scheduled_at) : text.none}</TableCell>
              <TableCell>
                <label className={styles.toggle}>
                  <Switch checked={task.enabled} disabled={pending || editing}
                    aria-label={text.enabled + " " + taskLabel(task)}
                    onChange={enabled => apply([task], { enabled }, enabled ? "enable" : "disable")} />
                  <Badge variant={task.enabled ? "status-ready" : "status-muted"}>
                    {task.enabled ? text.enabled : text.disabled}
                  </Badge>
                </label>
              </TableCell>
            </tr>;
          })}</tbody>
        </Table>}
    </section>
  );
}
