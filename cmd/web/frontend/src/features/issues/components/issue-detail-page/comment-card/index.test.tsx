import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import "@/lib/i18n";
import type { Comment } from "@/lib/types";
import { CommentCard } from "./index";

const comment: Comment = {
  id: 1,
  issueId: 24,
  author: "codex",
  type: "progress",
  body: "Implemented the context menu icons.",
  createdAt: "2026-07-31T08:29:15.000Z",
};

describe("CommentCard", () => {
  it.each([undefined, "", "   \n "])("keeps the full legacy body without details (%j)", (details) => {
    const body = "Long legacy comment ".repeat(100) + "end";
    const legacy = { ...comment, body, details };
    render(<CommentCard comment={legacy} />);
    expect(screen.getByText(body)).toBeVisible();
    expect(screen.queryByRole("button", { name: "Show details" })).toBeNull();
  });

  it("keeps disclosure state separate and resets it for a replacement comment", async () => {
    const user = userEvent.setup();
    const first = { ...comment, details: "- First step\n\n```\nlog output\n```" };
    const second = { ...comment, id: 2, type: "handoff", details: "Second report" } as const;
    const cards = (id: number) => (
      <>
        <CommentCard comment={{ ...first, id }} />
        <CommentCard comment={second} />
      </>
    );
    const { rerender } = render(cards(1));
    const [a, b] = screen.getAllByRole("button", { name: "Show details", expanded: false });
    expect(screen.queryByRole("listitem")).toBeNull();
    await user.click(a);
    expect(a).toHaveAttribute("aria-expanded", "true");
    const panel = document.getElementById(a.getAttribute("aria-controls")!)!;
    expect(within(panel).getByRole("listitem")).toHaveTextContent("First step");
    expect(panel.querySelector("pre code")).toHaveTextContent("log output");
    expect(b).toHaveAttribute("aria-expanded", "false");
    await user.click(b);
    rerender(cards(3));
    expect(screen.queryByRole("listitem")).toBeNull();
    expect(screen.getByText("Second report")).toBeVisible();
  });

  it("renders an icon for the continue action", async () => {
    const user = userEvent.setup();
    const onContinueWithComment = vi.fn();

    render(
      <CommentCard comment={comment} onContinueWithComment={onContinueWithComment} />,
    );

    await user.click(screen.getByRole("button", { name: "Comment actions for codex" }));
    const menu = screen.getByRole("menu", { name: "Comment actions for codex" });
    const action = within(menu).getByRole("menuitem", { name: "Write a comment…" });

    expect(action.querySelector(".lucide-arrow-right")).toBeInTheDocument();
    await user.click(action);
    expect(onContinueWithComment).toHaveBeenCalledOnce();
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("selects the Ok shortcut with its separate label and body", async () => {
    const user = userEvent.setup();
    const onContinueWithComment = vi.fn();

    render(<CommentCard comment={comment} onContinueWithComment={onContinueWithComment} />);

    await user.click(screen.getByRole("button", { name: "Comment actions for codex" }));
    expect(screen.getByRole("menuitem", { name: "Retry" })).toBeVisible();
    await user.click(screen.getByRole("menuitem", { name: "Ok" }));

    expect(onContinueWithComment).toHaveBeenCalledWith({ id: "ok", label: "Ok", body: "Ok" });
  });

  it("prevents another shortcut selection while submitting", async () => {
    const user = userEvent.setup();
    let resolveSubmission: () => void = () => undefined;
    const onContinueWithComment = vi.fn(
      () => new Promise<void>((resolve) => { resolveSubmission = resolve; }),
    );

    render(<CommentCard comment={comment} onContinueWithComment={onContinueWithComment} />);

    const trigger = screen.getByRole("button", { name: "Comment actions for codex" });
    await user.click(trigger);
    await user.click(screen.getByRole("menuitem", { name: "Ok" }));

    expect(trigger).toBeDisabled();
    expect(onContinueWithComment).toHaveBeenCalledTimes(1);
    resolveSubmission();
    await waitFor(() => expect(trigger).toBeEnabled());
  });
});
