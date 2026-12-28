import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import "@/lib/i18n";
import type { Comment } from "@/lib/types";
import { CommentContent } from "./index";

const comment: Comment = {
  id: 1,
  issueId: 24,
  author: "codex",
  type: "progress",
  body: "Long legacy comment ".repeat(100) + "end",
  createdAt: "2026-07-31T08:29:15.000Z",
};

const markdown = "- First step\n\n```\nlog output\n```";

describe("CommentContent", () => {
  it.each([
    { name: "missing", details: undefined, showToggle: false },
    { name: "empty", details: "", showToggle: false },
    { name: "whitespace-only", details: "   \n ", showToggle: false },
    { name: "Markdown", details: markdown, showToggle: true },
  ])("keeps the full body with $name details (showToggle=$showToggle)", ({ details, showToggle }) => {
    render(<CommentContent comment={{ ...comment, details }} emptyText="No body" />);
    expect(screen.getByText(comment.body)).toBeVisible();
    const toggle = screen.queryByRole("button", { name: "Show details" });
    expect(toggle !== null).toBe(showToggle);
  });

  it("renders Markdown in the controlled panel only after expansion", async () => {
    const user = userEvent.setup();
    render(<CommentContent comment={{ ...comment, details: markdown }} emptyText="No body" />);
    const toggle = screen.getByRole("button", { name: "Show details", expanded: false });
    expect(screen.queryByText("First step")).toBeNull();
    await user.click(toggle);
    const panel = document.getElementById(toggle.getAttribute("aria-controls")!)!;
    expect(within(panel).getByRole("listitem")).toHaveTextContent("First step");
    expect(panel.querySelector("pre code")).toHaveTextContent("log output");
  });
});
