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

  return (
    <div className={styles.content}>
      <Markdown className={className} content={comment.body} emptyText={emptyText} />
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
