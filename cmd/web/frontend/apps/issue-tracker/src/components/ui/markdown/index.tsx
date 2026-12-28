import type { ComponentProps } from "react";
import { Markdown as View } from "@tasq/ui/markdown";
import { rewriteAttachmentURLs } from "../rewrite-attachment-urls";

export function Markdown(props: Omit<ComponentProps<typeof View>, "transformContent">) {
  return <View {...props} transformContent={rewriteAttachmentURLs} />;
}
