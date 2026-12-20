import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import "@/lib/i18n";
import { AutoMergeControl } from "./index";

it("distinguishes a pending request from an active run and prevents duplicate stops", async () => {
  const user = userEvent.setup();
  const props = { change: vi.fn(), id: 42, disabled: false };
  const { rerender } = render(<AutoMergeControl {...props} state="idle" />);
  await user.click(screen.getByRole("checkbox"));
  expect(props.change).toHaveBeenCalledWith("start");
  rerender(<AutoMergeControl {...props} state="pending" />);
  expect(screen.getByRole("checkbox")).toBeChecked();
  expect(screen.getByRole("checkbox")).toBeDisabled();
  rerender(<AutoMergeControl {...props} state="running" />);
  expect(screen.getByText("Auto Merging")).toBeInTheDocument();
  await user.click(screen.getByRole("button"));
  expect(props.change).toHaveBeenCalledWith("stop");
  rerender(<AutoMergeControl {...props} state="stopping" />);
  expect(screen.getByRole("button")).toBeDisabled();
  rerender(<AutoMergeControl {...props} state="no_session" />);
  expect(screen.getByRole("checkbox")).toBeDisabled();
});
