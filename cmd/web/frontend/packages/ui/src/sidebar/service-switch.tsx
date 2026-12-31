import { useEffect, useRef, useState } from "react";
import { Button } from "../button";
import { IconProxy } from "../icon-proxy";
import { probe } from "./probe";
import styles from "./index.module.css";

export type ServiceSwitchProps = {
  target: string;
  service: string;
  path: string | null;
  labels: { switchService: string; checking: string; unavailable: string };
};

export function ServiceSwitch({ target, service, path, labels }: ServiceSwitchProps) {
  const [status, setStatus] = useState<"idle" | "checking" | "offline">("idle");
  const request = useRef<AbortController | null>(null);
  const disabled = path === null || status === "checking";

  useEffect(() => () => request.current?.abort(), []);

  async function switchService() {
    if (path === null || status === "checking") return;
    const controller = new AbortController();
    request.current = controller;
    setStatus("checking");
    const timer = window.setTimeout(() => {
      if (controller.signal.aborted) return;
      controller.abort();
      setStatus("offline");
    }, 2500);
    const origin = await probe(service, controller.signal).catch(() => null);
    window.clearTimeout(timer);
    if (controller.signal.aborted) return;
    setStatus(origin ? "idle" : "offline");
    if (origin) location.assign(origin + path);
  }

  return (
    <div className={styles.service}>
      <Button
        variant="secondary"
        className={styles.trigger}
        aria-label={labels.switchService + ": " + target}
        aria-disabled={disabled}
        onClick={switchService}
      >
        {target}
        <IconProxy name="arrow-right" size={16} />
      </Button>
      <span aria-live="polite" className={styles.serviceStatus}>
        {status === "checking" ? labels.checking : status === "offline" ? labels.unavailable : ""}
      </span>
    </div>
  );
}
