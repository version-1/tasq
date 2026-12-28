import { ToastStack as ToastView } from "@tasq/ui/toast";
import { useSyncExternalStore } from "react";
import { useTranslation } from "react-i18next";
import { toastStore } from "@/lib/toast";

export function ToastStack() {
  const { t } = useTranslation();
  const toasts = useSyncExternalStore(
    toastStore.subscribe,
    toastStore.getSnapshot,
    toastStore.getSnapshot,
  );

  return (
    <ToastView
      toasts={toasts}
      onDismiss={toastStore.dismiss}
      labels={{
        region: t("toast.region"),
        dismiss: t("toast.dismiss"),
        error: t("toast.error.title"),
        success: t("toast.success.title"),
      }}
    />
  );
}
