import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it, vi } from "vitest";
import { projectFixtures } from "@/mocks/fixtures/projects";
import { ManagedProject } from "./index";

const project = { ...projectFixtures[0], remote: "https://example.org/demo.git", revision: 7 };
afterEach(() => vi.unstubAllGlobals());

it("distinguishes queued and running sync from ready and retries failed preparation", async () => {
  const refresh = vi.fn();
  const fetch = vi.fn().mockResolvedValue(Response.json({ data: project }));
  vi.stubGlobal("fetch", fetch);
  const { rerender } = render(<ManagedProject project={{ ...project, operation: "sync" }} refresh={refresh} />);
  expect(screen.getByRole("status")).toHaveTextContent("Sync queued");
  rerender(<ManagedProject project={{ ...project, operation: "sync", claimed: true }} refresh={refresh} />);
  expect(screen.getByRole("status")).toHaveTextContent("Syncing");
  expect(screen.queryByRole("button")).toBeNull();
  rerender(<ManagedProject project={{ ...project, status: "failed", failureReason: "Clone failed" }} refresh={refresh} />);
  expect(screen.getByRole("alert")).toHaveTextContent("Clone failed");
  await userEvent.click(screen.getByText("Retry"));
  await waitFor(() => expect(refresh).toHaveBeenCalledWith("retry"));
  expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual({ action: "retry", revision: 7 });
});

it("requires the archived project key and displays protection errors", async () => {
  const fetch = vi.fn().mockResolvedValue(Response.json({
    error: { code: "protected", message: "Unpushed changes" },
  }, { status: 409 }));
  vi.stubGlobal("fetch", fetch);
  render(<ManagedProject project={{ ...project, status: "archived" }} refresh={vi.fn()} />);
  await userEvent.click(screen.getByText("Permanently delete"));
  expect(screen.getByText("Delete project")).toBeDisabled();
  await userEvent.type(screen.getByLabelText(/Type tasq/), "tasq");
  await userEvent.click(screen.getByText("Delete project"));
  expect(await screen.findByText(/Unpushed changes/)).toBeVisible();
  expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual({ action: "purge", revision: 7 });
});
