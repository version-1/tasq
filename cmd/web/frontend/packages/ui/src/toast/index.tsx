import { CircleAlert, CircleCheck, X } from "lucide-react";
import styles from "./index.module.css";

type Toast = { id: string; message: string; type: "error" | "success" };
type Labels = { region: string; dismiss: string; error: string; success: string };

export function ToastStack({ toasts, labels, onDismiss }: {
  toasts: readonly Toast[];
  labels: Labels;
  onDismiss: (id: string) => void;
}) {
  if (toasts.length === 0) {
    return null;
  }

  return (
    <section className={styles.stack} aria-label={labels.region} aria-live="polite">
      {toasts.map((toast) => (
        <ToastItem key={toast.id} toast={toast} labels={labels} onDismiss={onDismiss} />
      ))}
    </section>
  );
}

function ToastItem({
  toast,
  labels,
  onDismiss,
}: {
  toast: Toast;
  labels: Labels;
  onDismiss: (id: string) => void;
}) {
  const StatusIcon = toast.type === "error" ? CircleAlert : CircleCheck;

  return (
    <article className={`${styles.toast} ${styles[toast.type]}`} role="status">
      <span className={styles.iconBubble} aria-hidden="true">
        <StatusIcon className={styles.statusIcon} size={20} strokeWidth={2.5} />
      </span>
      <div className={styles.content}>
        <p className={styles.title}>{labels[toast.type]}</p>
        <p className={styles.message}>{toast.message}</p>
      </div>
      <button
        type="button"
        className={styles.dismiss}
        aria-label={labels.dismiss}
        title={labels.dismiss}
        onClick={() => onDismiss(toast.id)}
      >
        <X aria-hidden="true" size={18} strokeWidth={2} />
      </button>
    </article>
  );
}
