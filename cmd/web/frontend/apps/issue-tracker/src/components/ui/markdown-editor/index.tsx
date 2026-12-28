import type { ComponentProps } from "react";
import { MarkdownEditor as View } from "@tasq/ui/markdown-editor";
import { rewriteAttachmentURLs } from "../rewrite-attachment-urls";

export function MarkdownEditor(props: Omit<ComponentProps<typeof View>, "transformContent">) {
  return <View {...props} transformContent={rewriteAttachmentURLs} />;
}
