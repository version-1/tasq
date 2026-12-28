import { useCallback, useEffect, useState } from "react";
import { loadOverview } from "../../lib/overview";

type Overview = Awaited<ReturnType<typeof loadOverview>>;

export function useOverview(detail: boolean) {
  const [result, setResult] = useState<Overview | "loading" | "error">("loading");
  const [attempt, setAttempt] = useState(0);

  const [dirty, setDirty] = useState(false);
  useEffect(() => {
    if (!detail && dirty) {
      setDirty(false);
      retry();
    }
  }, [detail, dirty]);

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    loadOverview(signal).then(
      data => { if (!signal.aborted) setResult(data); },
      () => { if (!signal.aborted) setResult("error"); },
    );
    return () => controller.abort();
  }, [attempt]);

  function retry() {
    setResult("loading");
    setAttempt(value => value + 1);
  }

  const invalidate = useCallback(() => setDirty(true), []);
  return { result: !detail && dirty ? "loading" as const : result, retry, invalidate };
}
