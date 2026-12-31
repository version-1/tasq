import { i18n } from "./i18n";
import type { IssueStatus, IssueSummary, Project, Summary } from "./types";

const preferenceKey = "tasq.desktopNotifications";
const snapshotKey = "tasq.notificationSnapshot";
const focusLock = "tasq.focus";

export type NotificationState = "unsupported" | "denied" | "on" | "off";

export function notificationState(): NotificationState {
  if (!window.Notification || !navigator.locks) return "unsupported";
  if (Notification.permission === "denied") return "denied";
  return Notification.permission === "granted" && localStorage.getItem(preferenceKey) === "on"
    ? "on" : "off";
}

export async function setNotifications(enabled: boolean) {
  if (enabled && Notification.permission !== "granted") {
    if (await Notification.requestPermission() !== "granted") return;
  }
  localStorage.setItem(preferenceKey, enabled ? "on" : "off");
}

// A shared lock is released automatically if the focused tab closes.
export function trackFocus() {
  let release: (() => void) | undefined;
  function sync() {
    release?.();
    release = undefined;
    if (!document.hasFocus() || document.hidden) return;
    const focused = new Promise<void>((resolve) => { release = resolve; });
    void navigator.locks.request(focusLock, { mode: "shared" }, () => focused);
  }
  sync();
  window.addEventListener("focus", sync);
  window.addEventListener("blur", sync);
  document.addEventListener("visibilitychange", sync);
  return () => {
    release?.();
    window.removeEventListener("focus", sync);
    window.removeEventListener("blur", sync);
    document.removeEventListener("visibilitychange", sync);
  };
}

type Snapshot = { time: string; statuses: Record<number, IssueStatus> };

export function snapshot(summary: Summary): Snapshot {
  // The tracker emits UTC timestamps with variable fractional precision.
  const [seconds, fraction = ""] = summary.generatedAt.replace(/Z$/, "").split(".");
  const time = seconds + fraction.padEnd(9, "0");
  const statuses: Snapshot["statuses"] = {};
  for (const column of summary.columns) {
    for (const issue of column.issues) statuses[issue.id] = issue.status;
  }
  return { time, statuses };
}

export function notificationChanges(baseline: Snapshot, summary: Summary) {
  return summary.columns.flatMap((column) => column.issues).filter((issue) => {
    const previous = baseline.statuses[issue.id];
    return previous !== undefined && previous !== issue.status &&
      (issue.status === "review" || issue.status === "blocked");
  });
}

function sharedSnapshot(): Snapshot | null {
  const stored = localStorage.getItem(snapshotKey);
  if (!stored) return null;
  try {
    const value = JSON.parse(stored);
    if (typeof value?.time === "string" && value.statuses &&
        typeof value.statuses === "object" && !Array.isArray(value.statuses)) {
      return value;
    }
  } catch {
    // The next successful poll replaces invalid data using this tab's baseline.
  }
  return null;
}

export async function checkTransitions(
  previous: Snapshot,
  current: Snapshot,
  summary: Summary,
  projects: Project[],
  navigate: (path: string) => void,
) {
  await navigator.locks.request(snapshotKey, async () => {
    if (notificationState() !== "on") return;
    // Prefer the newest poll across tabs, including this tab's initial baseline.
    const shared = sharedSnapshot();
    const baseline = shared && shared.time > previous.time ? shared : previous;
    if (current.time <= baseline.time) return;
    localStorage.setItem(snapshotKey, JSON.stringify(current));
    const changes = notificationChanges(baseline, summary);
    if (!changes.length) return;
    // Consume transitions even when another tab has focus.
    await navigator.locks.request(focusLock, { ifAvailable: true }, (lock) => {
      if (!lock || document.hasFocus() || notificationState() !== "on") return;
      const { title, body, path } = notificationContent(changes, projects);
      const notification = new Notification(title, { body });
      notification.onclick = () => {
        window.focus();
        navigate(path);
        notification.close();
      };
    });
  });
}

function notificationContent(changes: IssueSummary[], projects: Project[]) {
  if (changes.length === 1) {
    const [issue] = changes;
    const project = projects.find((item) => item.id === issue.projectId);
    const status = i18n.t(issue.status === "review" ? "notifications.review" : "notifications.blocked");
    return {
      title: `${status} — ${project?.name || issue.projectKey} #${issue.id}`,
      body: issue.title,
      path: `/issues/${issue.id}`,
    };
  }
  const review = changes.filter((issue) => issue.status === "review").length;
  return {
    title: i18n.t("notifications.total", { count: changes.length }),
    body: i18n.t("notifications.counts", { review, blocked: changes.length - review }),
    path: "/dashboard",
  };
}
