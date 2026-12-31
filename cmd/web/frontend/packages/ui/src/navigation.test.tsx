import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { Breadcrumb } from "./breadcrumb";
import { Header } from "./header";
import { Sidebar } from "./sidebar";
import type { NavigationLink } from "./navigation";

const Link: NavigationLink = ({ to, ...props }) => <a href={to} {...props} />;

it("renders injected navigation, search and actions without a router", async () => {
  const create = vi.fn();
  render(
    <Header
      Link={Link}
      breadcrumb={
        <Breadcrumb
          Link={Link}
          label="Path"
          items={[{ label: "Home", href: "/start" }, { label: "Files", href: "/files" }]}
        />
      }
      title="Documents"
      utilities={<input type="search" aria-label="Filter" />}
      create={{ label: "New", onClick: create }}
      viewsLabel="Views"
      tabs={[{ label: "Saved", href: "/saved", active: true }]}
    />,
  );
  expect(screen.getByRole("link", { name: "Home" })).toHaveAttribute("href", "/start");
  expect(screen.getByText("Files")).toHaveAttribute("aria-current", "page");
  expect(screen.getByRole("link", { name: "Saved" })).toHaveAttribute("href", "/saved");
  expect(screen.getByRole("link", { name: "Saved" })).toHaveAttribute("aria-current", "page");
  expect(screen.getByRole("searchbox", { name: "Filter" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "New" }));
  expect(create).toHaveBeenCalledOnce();
});

it("forwards sidebar actions and the selected theme", async () => {
  const add = vi.fn();
  const change = vi.fn();
  render(
    <Sidebar
      Link={Link}
      brand="Example"
      home={{ label: "Home", href: "/" }}
      navigationLabel="Navigation"
      navigation={[]}
      section={{
        title: "Folders", label: "Folders", addLabel: "Add", onAdd: add,
        items: [{ label: "Files", href: "/files" }],
      }}
      settings={{ label: "Preferences", href: "/preferences" }}
      themeLabel="Dark"
      isDarkMode={false}
      onDarkModeChange={change}
      buildInfo={{ version: "v1", commit: "abc" }}
    />,
  );
  expect(screen.getByRole("link", { name: "Files" })).toHaveAttribute("href", "/files");
  expect(screen.getByText("v1")).toHaveAttribute("title", "commit: abc");
  await userEvent.click(screen.getByRole("button", { name: "Add" }));
  await userEvent.click(screen.getByRole("checkbox", { name: "Dark" }));
  expect(add).toHaveBeenCalledOnce();
  expect(change).toHaveBeenCalledWith(true);
});
