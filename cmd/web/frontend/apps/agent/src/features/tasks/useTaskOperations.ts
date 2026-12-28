import { useRef, useState } from "react";
import { TaskError } from "../../lib/tasks";

export type Operation = {
  key: string;
  label: string;
  action: "enable" | "disable" | "create" | "save";
  run: () => Promise<void | number>;
};

type Outcome = Operation & { createdId?: number; error?: "unknown" | "missing" | "invalid" | "conflict" | "failed" };

async function execute(operation: Operation): Promise<Outcome> {
  try {
    const createdId = await operation.run();
    return { ...operation, createdId: createdId ?? undefined, error: undefined };
  } catch (error) {
    const status = error instanceof TaskError ? error.status : undefined;
    // Only documented rejections are safe to replay for non-idempotent POSTs.
    if (operation.action === "create" && status !== 400 && status !== 404) {
      return { ...operation, error: "unknown" };
    }
    return { ...operation, error: status === 404 ? "missing" : status === 400 ? "invalid"
      : status === 409 ? "conflict" : "failed" };
  }
}

export function useTaskOperations(onComplete: () => void) {
  const locked = useRef(false);
  const [pending, setPending] = useState(false);
  const [results, setResults] = useState<Outcome[]>([]);

  async function submit(operations: Operation[], retry = false) {
    if (locked.current || !operations.length) return;
    locked.current = true;
    setPending(true);
    if (!retry) setResults([]);
    try {
      const queue = operations.values();
      const updates = new Map<string, Outcome>();
      async function worker() {
        for (const operation of queue) updates.set(operation.key, await execute(operation));
      }
      await Promise.all(Array.from({ length: Math.min(6, operations.length) }, worker));
      setResults((retry ? results : operations).map(item => updates.get(item.key) ?? item));
      onComplete();
    } finally {
      locked.current = false;
      setPending(false);
    }
  }

  return {
    pending, results, submit,
    retryFailed: (visible: Set<string>) =>
      submit(results.filter(item => item.error && item.error !== "unknown" && visible.has(item.key)), true),
  };
}

export type TaskOperations = ReturnType<typeof useTaskOperations>;
