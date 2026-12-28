import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { createChangeRequest, fetchComments } from "@/lib/api";
import type { CommentListResponse } from "@/lib/types";
import "@/lib/i18n";
import { ResolveIssueDialog } from "./index";

vi.mock("@/lib/api", () => ({
  createChangeRequest: vi.fn(),
  fetchComments: vi.fn(),
}));

describe("ResolveIssueDialog", () => {
  beforeEach(() => vi.clearAllMocks());

  it("toggles blocker details by keyboard without changing or submitting the draft", async () => {
    const user = userEvent.setup();
    vi.mocked(createChangeRequest).mockResolvedValue({} as never);
    render(
      <ResolveIssueDialog
        issueID={42}
        issueTitle="Deployment blocked"
        loadLatestBlocker={async () => ({
          id: 7,
          issueId: 42,
          author: "runner",
          type: "blocker",
          body: "**Approval needed**",
          details: "Check CI",
          createdAt: "2026-08-14T00:00:00.000Z",
        })}
        onCancel={vi.fn()}
        onMoveIssueReady={vi.fn()}
        onSuccess={vi.fn()}
      />,
    );
    expect(await screen.findByText("Approval needed")).toBeVisible();
    expect(screen.queryByText("Check CI")).toBeNull();
    const input = screen.getByRole("textbox", { name: "Change request" });
    await user.type(input, "Approved");
    const toggle = screen.getByRole("button", { name: "Show details", expanded: false });
    toggle.focus();
    await user.keyboard("{Enter}");
    expect(screen.getByText("Check CI")).toBeVisible();
    expect(toggle).toHaveAttribute("aria-expanded", "true");
    expect(toggle).toHaveAccessibleName("Hide details");
    await user.keyboard(" ");
    expect(toggle).toHaveAttribute("aria-expanded", "false");
    expect(screen.queryByText("Check CI")).toBeNull();
    expect(input).toHaveValue("Approved");
    expect(createChangeRequest).not.toHaveBeenCalled();
    await user.click(screen.getByRole("button", { name: "Continue with comment" }));
    expect(createChangeRequest).toHaveBeenCalledWith(42, {
      author: "reviewer",
      body: "Approved",
    }, { silent: true });
  });

  it("renders the approval reason literally while preserving summary Markdown", async () => {
    const reason = "**Install** [link](https://example.org)\n\n# heading";
    render(
      <ResolveIssueDialog
        issueID={42}
        issueTitle="Approval required"
        loadLatestBlocker={async () => ({
          id: 7,
          issueId: 42,
          author: "tasq",
          type: "blocker",
          body: "Running `zsh` requires approval.\n\n" + reason,
          details: "```text\nOperation test failed.\n\nError: approval_required: denied\n```",
          createdAt: "2026-08-14T00:00:00.000Z",
        })}
        onCancel={vi.fn()}
        onMoveIssueReady={vi.fn()}
        onSuccess={vi.fn()}
      />,
    );
    expect((await screen.findByText("zsh")).tagName).toBe("CODE");
    expect(screen.getByText(/\*\*Install\*\*/).textContent).toBe(reason);
    expect(screen.queryByRole("link")).toBeNull();
  });

  it("keeps expanded blocker details scrolled when the parent rerenders", async () => {
    const user = userEvent.setup();
    const details = "payload: " + "x".repeat(500);
    const props = {
      issueID: 42,
      issueTitle: "Approval required",
      loadLatestBlocker: async () => ({
        id: 7,
        issueId: 42,
        author: "runner",
        type: "blocker" as const,
        body: "Approval needed",
        details: "```\n" + details + "\n```",
        createdAt: "2026-08-14T00:00:00.000Z",
      }),
      onCancel: vi.fn(),
      onMoveIssueReady: vi.fn(),
      onSuccess: vi.fn(),
    };
    const { rerender } = render(<ResolveIssueDialog {...props} />);
    await user.click(await screen.findByRole("button", { name: "Show details" }));
    const codeBlock = () => screen.getByText(details).closest("pre")!;
    codeBlock().scrollLeft = 120;

    rerender(<ResolveIssueDialog {...props} />);
    expect(codeBlock().scrollLeft).toBe(120);
  });

  it("copies the original blocker Markdown without submitting the form", async () => {
    const user = userEvent.setup();
    const body = "**Approval required**\n\n- Check CI";
    render(
      <ResolveIssueDialog
        issueID={42}
        issueTitle="Approval request blocked"
        loadLatestBlocker={async () => ({
          id: 7,
          issueId: 42,
          author: "runner",
          type: "blocker",
          body,
          createdAt: "2026-08-14T00:00:00.000Z",
        })}
        onCancel={vi.fn()}
        onMoveIssueReady={vi.fn()}
        onSuccess={vi.fn()}
      />,
    );

    await user.click(await screen.findByRole("button", { name: "Copy latest blocker comment" }));
    expect(await navigator.clipboard.readText()).toBe(body);
    expect(createChangeRequest).not.toHaveBeenCalled();
  });

  it("shows the latest blocker and immediately submits a shortcut", async () => {
    const user = userEvent.setup();
    const onMoveIssueReady = vi.fn().mockResolvedValue(undefined);
    const onSuccess = vi.fn();
    vi.mocked(fetchComments).mockResolvedValue({
      data: [{
        id: 7,
        issueId: 42,
        author: "runner",
        type: "blocker",
        body: "Approval reason was missing.",
        createdAt: "2026-08-14T00:00:00.000Z",
      }],
      meta: { cursor: 0, limit: 100, direction: "forward", nextCursor: null },
    } satisfies CommentListResponse);
    vi.mocked(createChangeRequest).mockResolvedValue({} as never);

    render(
      <ResolveIssueDialog
        issueID={42}
        issueTitle="Approval request blocked"
        onCancel={vi.fn()}
        onMoveIssueReady={onMoveIssueReady}
        onSuccess={onSuccess}
      />,
    );

    expect(await screen.findByText("Approval reason was missing.")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Retry" }));

    await waitFor(() => {
      expect(createChangeRequest).toHaveBeenCalledWith(42, {
        author: "reviewer",
        body: "Retry",
      }, { silent: true });
    });
    expect(onMoveIssueReady).toHaveBeenCalledOnce();
    expect(onSuccess).toHaveBeenCalledOnce();
  });

  it("keeps submissions disabled and allows retrying when blocker loading fails", async () => {
    const user = userEvent.setup();
    vi.mocked(fetchComments)
      .mockRejectedValueOnce(new Error("comments unavailable"))
      .mockResolvedValueOnce({
        data: [{
          id: 7,
          issueId: 42,
          author: "runner",
          type: "blocker",
          body: "Recovered blocker.",
          createdAt: "2026-08-14T00:00:00.000Z",
        }],
        meta: { cursor: 0, limit: 100, direction: "forward", nextCursor: null },
      } satisfies CommentListResponse);

    render(
      <ResolveIssueDialog
        issueID={42}
        issueTitle="Approval request blocked"
        onCancel={vi.fn()}
        onMoveIssueReady={vi.fn()}
        onSuccess={vi.fn()}
      />,
    );

    expect(await screen.findByRole("alert")).toHaveTextContent("comments unavailable");
    expect(screen.getByRole("button", { name: "Retry" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Continue with comment" })).toBeDisabled();

    expect(screen.queryByRole("button", { name: "Copy latest blocker comment" })).toBeNull();
    await user.click(screen.getByRole("button", { name: "Reload" }));
    expect(await screen.findByText("Recovered blocker.")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Retry" })).toBeEnabled();
  });

  it("does not create a second request after status failure and dialog reopen", async () => {
    const user = userEvent.setup();
    const onMoveIssueReady = vi.fn()
      .mockRejectedValueOnce(new Error("status unavailable"))
      .mockResolvedValueOnce(undefined);
    const onRequestCreated = vi.fn();
    vi.mocked(fetchComments).mockResolvedValue({
      data: [{
        id: 7,
        issueId: 42,
        author: "runner",
        type: "blocker",
        body: "Retry deployment.",
        createdAt: "2026-08-14T00:00:00.000Z",
      }],
      meta: { cursor: 0, limit: 100, direction: "forward", nextCursor: null },
    } satisfies CommentListResponse);
    vi.mocked(createChangeRequest).mockResolvedValue({} as never);

    const firstDialog = render(
      <ResolveIssueDialog
        issueID={42}
        issueTitle="Deployment blocked"
        onCancel={vi.fn()}
        onMoveIssueReady={onMoveIssueReady}
        onRequestCreated={onRequestCreated}
        onSuccess={vi.fn()}
      />,
    );

    await screen.findByText("Retry deployment.");
    await user.click(screen.getByRole("button", { name: "Retry" }));
    expect(await screen.findByText("status unavailable")).toBeInTheDocument();
    expect(screen.getByRole("textbox", { name: "Change request" })).toHaveValue("Retry");
    expect(screen.getByRole("textbox", { name: "Change request" })).toHaveAttribute("readonly");
    expect(onRequestCreated).toHaveBeenCalledWith("Retry");

    firstDialog.unmount();
    render(
      <ResolveIssueDialog
        initialBody="Retry"
        initialRequestCreated
        issueID={42}
        issueTitle="Deployment blocked"
        loadLatestBlocker={async () => ({
          id: 7,
          issueId: 42,
          author: "runner",
          type: "blocker",
          body: "Retry deployment.",
          createdAt: "2026-08-14T00:00:00.000Z",
        })}
        onCancel={vi.fn()}
        onMoveIssueReady={onMoveIssueReady}
        onSuccess={vi.fn()}
      />,
    );

    await screen.findByText("Retry deployment.");
    await user.click(screen.getByRole("button", { name: "Continue with comment" }));
    expect(createChangeRequest).toHaveBeenCalledOnce();
    expect(onMoveIssueReady).toHaveBeenCalledTimes(2);
  });
});
