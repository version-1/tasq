import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Markdown } from "@/components/ui/markdown";
import type { Comment } from "@/lib/types";
import styles from "./index.module.css";

export function CommentContent({
  comment,
  className,
  emptyText,
}: {
  comment: Comment;
  className?: string;
  emptyText: string;
}) {
  const { t } = useTranslation();
  const detailsID = useId();
  const [expanded, setExpanded] = useState(false);

  // Generated approval comments have a Markdown summary followed by literal app-server text.
  const separator = comment.author === "tasq" && comment.type === "blocker" &&
    /\nError: approval(?:_required| required)/.test(comment.details ?? "")
    ? comment.body.indexOf("\n\n")
    : -1;
  const summary = separator < 0 ? comment.body : comment.body.slice(0, separator);

  return (
    <div className={styles.content}>
      <div className={className}>
        <Markdown content={summary} emptyText={emptyText} />
        {separator >= 0 ? (
          <div className={styles.approvalReason}>{comment.body.slice(separator + 2)}</div>
        ) : null}
      </div>
      {comment.details?.trim() ? (
        <>
          <Button
            aria-controls={detailsID}
            aria-expanded={expanded}
            size="compact"
            variant="tertiary"
            onClick={() => setExpanded(!expanded)}
          >
            {t(expanded ? "issues.detailPage.hideDetails" : "issues.detailPage.showDetails")}
          </Button>
          <div id={detailsID} hidden={!expanded}>
            {expanded ? (
              <Markdown className={className} content={comment.details} emptyText="" />
            ) : null}
          </div>
        </>
      ) : null}
    </div>
  );
}
