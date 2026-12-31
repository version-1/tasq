import { act, render, renderHook, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SettingsView } from "@/features/settings/components/settings-view";
import { MemoryRouter } from "react-router-dom";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { storyIssue } from "@/stories/fixtures";
import { projectFixtures } from "@/mocks/fixtures/projects";
import type { IssueStatus, Summary } from "@/lib/types";
import { i18n } from "@/lib/i18n";
import { trackFocus } from "@/lib/desktop-notifications";
import { useDesktopNotifications } from "./use-desktop-notifications";

const navigate = vi.hoisted(() => vi.fn());
vi.mock("react-router-dom", async (original) => ({
  ...await original<typeof import("react-router-dom")>(),
  useNavigate: () => navigate,
}));

const sent: TestNotification[] = [];
class TestNotification {
  static permission: NotificationPermission = "default";
  static requestPermission = vi.fn(async () => TestNotification.permission);
  onclick = () => {};
  close = vi.fn();
  constructor(public title: string, public options: NotificationOptions) {
    sent.push(this);
  }
}

function poll(second: number, ...statuses: IssueStatus[]): Summary {
  return {
    generatedAt: new Date(second * 1000).toISOString(),
    columns: statuses.map((status, i) => ({
      status, title: status,
      issues: [{ ...storyIssue(i), id: i + 1, projectId: projectFixtures[i].id, status }],
    })),
  };
}

function tab(initialProps: Summary) {
  return renderHook((summary) => useDesktopNotifications(summary, projectFixtures), {
    initialProps, wrapper: MemoryRouter,
  });
}

beforeEach(() => {
  sent.length = 0;
  TestNotification.permission = "granted";
  vi.stubGlobal("Notification", TestNotification);
  vi.spyOn(window, "focus").mockImplementation(() => {});
  vi.spyOn(document, "hasFocus").mockReturnValue(false);
  let focused = false;
  const locks = {
    async request(_name: string, options: LockOptions | (() => Promise<void>), run: (lock: object | null) => void) {
      if (typeof options === "function") return options();
      if (options.ifAvailable) return run(focused ? null : {});
      focused = true;
      await run({});
      focused = false;
    },
  };
  vi.stubGlobal("navigator", Object.assign(Object.create(navigator), { locks }));
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.clearAllMocks();
});

it("asks for permission only when the settings switch is turned on", async () => {
  TestNotification.permission = "default";
  TestNotification.requestPermission.mockImplementationOnce(async () => {
    TestNotification.permission = "granted";
    return "granted";
  });
  const summary = poll(0, "review");
  function Settings() {
    const notifications = useDesktopNotifications(summary, projectFixtures);
    return <SettingsView
      notifications={notifications}
      language="en"
      refreshIntervalMs={3000}
      generatedAt={summary.generatedAt}
      onLanguageChange={vi.fn()}
      onRefreshIntervalChange={vi.fn()}
    />;
  }
  render(<Settings />, { wrapper: MemoryRouter });
  const toggle = screen.getByRole("checkbox", { name: "Desktop notifications" });
  expect(toggle).not.toBeChecked();
  expect(TestNotification.requestPermission).not.toHaveBeenCalled();
  const user = userEvent.setup();
  await user.click(toggle);
  expect(toggle).toBeChecked();
  await user.click(toggle);
  expect(toggle).not.toBeChecked();
  expect(TestNotification.requestPermission).toHaveBeenCalledOnce();
});

it("requires opt-in and permission, persists the choice and syncs across tabs", async () => {
  TestNotification.permission = "default";
  const { result } = tab(poll(0, "review"));
  expect(result.current.state).toBe("off");
  expect(TestNotification.requestPermission).not.toHaveBeenCalled();
  await act(() => result.current.change(true));
  expect(TestNotification.requestPermission).toHaveBeenCalledOnce();
  expect(result.current.state).toBe("off");
  TestNotification.permission = "granted";
  await act(() => result.current.change(true));
  expect(tab(poll(1, "review")).result.current.state).toBe("on");
  localStorage.clear();
  act(() => { window.dispatchEvent(new StorageEvent("storage")); });
  expect(result.current.state).toBe("off");
  TestNotification.permission = "denied";
  act(() => { window.dispatchEvent(new Event("focus")); });
  expect(result.current.state).toBe("denied");
});

it("skips initial and repeated states, then notifies again on re-entry", async () => {
  const { result, rerender } = tab(poll(0, "review"));
  await act(() => result.current.change(true));
  rerender(poll(1, "review"));
  rerender(poll(2, "failed"));
  expect(sent).toHaveLength(0);
  rerender(poll(3, "review"));
  rerender(poll(4, "review"));
  rerender(poll(5, "in_progress"));
  rerender(poll(6, "review"));
  expect(sent).toHaveLength(2);
  expect(sent[0].title).toBe(`👀 Ready for review — ${projectFixtures[0].name} #1`);
  expect(sent[0].options.body).toBe(storyIssue(0).title);
  sent[0].onclick();
  expect(navigate).toHaveBeenCalledWith("/issues/1");
  expect(window.focus).toHaveBeenCalled();
  expect(sent[0].close).toHaveBeenCalled();
});

it("groups projects once across tabs and ignores late polls", async () => {
  await i18n.changeLanguage("ja");
  const start = poll(0, "ready", "ready");
  const first = tab(start);
  await act(() => first.result.current.change(true));
  const second = tab(start);
  first.rerender(poll(2, "review", "blocked"));
  second.rerender(poll(1, "ready", "blocked"));
  second.rerender(poll(3, "review", "blocked"));
  expect(sent).toHaveLength(1);
  expect(sent[0].title).toContain("2件");
  expect(sent[0].options.body).toBe("レビュー待ち 1件・ブロック中 1件");
  sent[0].onclick();
  expect(navigate).toHaveBeenCalledWith("/dashboard");
});

it("consumes changes while another tab is focused without replaying them", async () => {
  const { result, rerender } = tab(poll(0, "ready"));
  await act(() => result.current.change(true));
  vi.mocked(document.hasFocus).mockReturnValueOnce(true);
  const release = trackFocus();
  rerender(poll(1, "blocked"));
  release();
  await Promise.resolve();
  rerender(poll(2, "blocked"));
  expect(sent).toHaveLength(0);
  rerender(poll(3, "review"));
  expect(sent).toHaveLength(1);
  await act(() => result.current.change(false));
  rerender(poll(4, "blocked"));
  expect(sent).toHaveLength(1);
});

it("recovers a damaged shared snapshot from the last poll in this tab", async () => {
  const { result, rerender } = tab(poll(0, "ready"));
  await act(() => result.current.change(true));
  localStorage.setItem("tasq.notificationSnapshot", "{");
  rerender(poll(1, "blocked"));
  expect(sent).toHaveLength(1);
  expect(JSON.parse(localStorage.getItem("tasq.notificationSnapshot")!).statuses[1]).toBe("blocked");
  rerender(poll(2, "blocked"));
  expect(sent).toHaveLength(1);
});
