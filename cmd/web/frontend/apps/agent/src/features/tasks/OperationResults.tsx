import { Button } from "@tasq/ui/button";
import { labels, type Language } from "../../lib/labels";
import { taskLabels } from "../../lib/taskLabels";
import type { TaskOperations } from "./useTaskOperations";

type Props = {
  language: Language;
  operations: TaskOperations;
  visible: Set<string>;
};

export function OperationResults({ language, operations, visible }: Props) {
  const { pending, results, retryFailed } = operations;
  const text = labels[language];
  if (pending) return <p role="status">{text.updating}</p>;
  if (!results.length) return null;
  const actions = { ...taskLabels[language], ...text };
  const failures = results.filter(item => item.error);
  const retryCount = failures.filter(item => visible.has(item.key)).length;
  return <div aria-live="polite">
    <p role="status">{text.succeeded} {results.length - failures.length} · {text.failed} {failures.length}</p>
    {failures.length > 0 && <>
      <ul>{failures.map(item => <li key={item.key}>
        {actions[item.action]} {item.label} — {item.error && taskLabels[language][item.error]}
      </li>)}</ul>
      <Button size="compact" variant="secondary" disabled={!retryCount}
        onClick={() => retryFailed(visible)}>{text.retryVisible} ({retryCount})</Button>
    </>}
  </div>;
}
