import { useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  checkTransitions,
  notificationState,
  setNotifications,
  snapshot,
  trackFocus,
} from "@/lib/desktop-notifications";
import type { Project, Summary } from "@/lib/types";

export function useDesktopNotifications(summary: Summary | null, projects: Project[]) {
  const navigate = useNavigate();
  const [state, setState] = useState(notificationState);
  const previous = useRef<ReturnType<typeof snapshot> | null>(null);

  useEffect(() => {
    const sync = () => setState(notificationState());
    window.addEventListener("storage", sync);
    window.addEventListener("focus", sync);
    return () => {
      window.removeEventListener("storage", sync);
      window.removeEventListener("focus", sync);
    };
  }, []);

  useEffect(() => {
    if (state === "on") return trackFocus();
    previous.current = null;
  }, [state]);

  useEffect(() => {
    if (state !== "on" || !summary) return;
    const current = snapshot(summary);
    const baseline = previous.current;
    if (baseline && current.time <= baseline.time) return;
    previous.current = current;
    if (baseline) {
      void checkTransitions(baseline, current, summary, projects, navigate)
        .catch((error) => console.warn("Desktop notification failed", error));
    }
  }, [state, summary, projects, navigate]);

  async function change(enabled: boolean) {
    try {
      await setNotifications(enabled);
    } catch (error) {
      console.warn("Could not update desktop notifications", error);
    }
    setState(notificationState());
  }

  return { state, change };
}
