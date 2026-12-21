import { useCallback, useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { IconProxy } from "@/components/ui/icon-proxy";
import { toast } from "@/lib/toast";
import { CommentContent } from "@/features/issues/components/comment-content";
import type { Comment } from "@/lib/types";
import { builtInChangeRequestShortcuts } from "@/features/issues/change-request-shortcuts";
import { fetchLatestBlockerComment } from "@/features/issues/latest-blocker-comment";
import { ChangeRequestDialog } from "@/features/issues/components/change-request-dialog";
import styles from "./index.module.css";

type BlockerState =
  | { kind: "loading" }
  | { kind: "ready"; comment: Comment }
  | { kind: "error"; message: string };

export function ResolveIssueDialog({
  error,
  isMovingIssue,
  issueID,
  issueTitle,
  initialBody = "",
  initialRequestCreated = false,
  loadLatestBlocker = fetchLatestBlockerComment,
  onCancel,
  onMoveIssueReady,
  onRequestCreated,
  onSuccess,
}: {
  error?: string;
  isMovingIssue?: boolean;
  issueID: number;
  issueTitle: string;
  initialBody?: string;
  initialRequestCreated?: boolean;
  loadLatestBlocker?: (issueID: number) => Promise<Comment | null>;
  onCancel: () => void;
  onMoveIssueReady: () => Promise<void>;
  onRequestCreated?: (body: string) => void;
  onSuccess: () => void;
}) {
  const { t } = useTranslation();
  const [blockerState, setBlockerState] = useState<BlockerState>({ kind: "loading" });

  const loadBlocker = useCallback(async () => {
    setBlockerState({ kind: "loading" });
    try {
      const comment = await loadLatestBlocker(issueID);
      setBlockerState(
        comment
          ? { kind: "ready", comment }
          : { kind: "error", message: t("issues.resolve.blockerNotFound") },
      );
    } catch (caught) {
      setBlockerState({
        kind: "error",
        message:
          caught instanceof Error ? caught.message : t("issues.resolve.blockerLoadFailed"),
      });
    }
  }, [issueID, loadLatestBlocker, t]);

  useEffect(() => {
    void loadBlocker();
  }, [loadBlocker]);

  const blockerBody = blockerState.kind === "ready" ? blockerState.comment.body : "";

  async function copyBlocker() {
    try {
      await navigator.clipboard.writeText(blockerBody);
      toast.success({ message: t("toast.success.blockerCopied") });
    } catch {
      toast.error({ message: t("toast.error.clipboardUnavailable") });
    }
  }

  const context = (
    <section className={styles.blockerContext} aria-label={t("issues.resolve.latestBlocker")}>
      <div className={styles.blockerHeader}>
        <h3>{t("issues.resolve.latestBlocker")}</h3>
        {blockerBody.trim() ? (
          <Button
            aria-label={t("issues.resolve.copyBlocker")}
            title={t("issues.resolve.copyBlocker")}
            onClick={copyBlocker}
            size="compact"
            variant="tertiary"
          >
            <IconProxy name="copy" />
          </Button>
        ) : null}
      </div>
      {blockerState.kind === "loading" ? <p>{t("issues.resolve.loadingBlocker")}</p> : null}
      {blockerState.kind === "error" ? (
        <div className={styles.blockerError}>
          <p role="alert">{blockerState.message}</p>
          <button type="button" onClick={() => void loadBlocker()}>
            {t("issues.resolve.retryLoad")}
          </button>
        </div>
      ) : null}
      {blockerState.kind === "ready" ? (
        <CommentContent
          key={blockerState.comment.id}
          className={styles.blockerBody}
          comment={blockerState.comment}
          emptyText={t("issues.resolve.emptyBlocker")}
        />
      ) : null}
    </section>
  );

  return (
    <ChangeRequestDialog
      context={context}
      error={error}
      isMovingIssue={isMovingIssue}
      isSubmissionDisabled={blockerState.kind !== "ready"}
      issueID={issueID}
      issueTitle={issueTitle}
      initialBody={initialBody}
      initialRequestCreated={initialRequestCreated}
      onCancel={onCancel}
      onMoveIssueReady={onMoveIssueReady}
      onRequestCreated={onRequestCreated}
      onSuccess={onSuccess}
      shortcuts={builtInChangeRequestShortcuts.continue}
      variant="continue"
    />
  );
}
