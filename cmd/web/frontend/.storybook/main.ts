import { fileURLToPath } from "node:url";
import type { StorybookConfig } from "@storybook/react-vite";
import { mergeConfig } from "vite";

const config: StorybookConfig = {
  framework: "@storybook/react-vite",
  stories: ["../apps/issue-tracker/src/**/*.stories.@(ts|tsx)", "../packages/ui/src/**/*.stories.@(ts|tsx)"],
  addons: [],
  viteFinal: async (config) =>
    mergeConfig(config, {
      resolve: {
        alias: {
          "@": fileURLToPath(new URL("../apps/issue-tracker/src", import.meta.url)),
        },
      },
    }),
};

export default config;
