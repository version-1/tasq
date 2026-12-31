import { useEffect, useMemo, useState } from "react";
import { previewTaskSchedule, type SchedulePreview } from "../../lib/generated/agent";

export function usePreview(project?: number, start?: string, cron?: string) {
  const [attempt, setAttempt] = useState(0);
  const request = useMemo(() => ({ project, start, cron, attempt }), [project, start, cron, attempt]);
  const [result, setResult] = useState<{
    request: typeof request;
    data?: SchedulePreview;
    error?: "failed" | "badCron" | "invalid";
  }>();

  useEffect(() => {
    const { project, start, cron } = request;
    if (!project) return;
    const controller = new AbortController();
    const { signal } = controller;
    async function load(id: number) {
      try {
        const response = await previewTaskSchedule(id, {
          repeat: cron !== undefined, started_at: start, cron_formula: cron,
        }, { signal });
        if (signal.aborted) return;
        if (response.status === 200) setResult({ request, data: response.data });
        else if (response.status === 400) setResult({ request,
          error: response.data.code === "invalid_cron_formula" ? "badCron" : "invalid" });
        else setResult({ request, error: "failed" });
      } catch {
        if (!signal.aborted) setResult({ request, error: "failed" });
      }
    }
    const timer = window.setTimeout(() => load(project), cron === undefined ? 0 : 180);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [request]);

  return {
    ...(result?.request === request ? result : undefined),
    retry: () => setAttempt(value => value + 1),
  };
}
