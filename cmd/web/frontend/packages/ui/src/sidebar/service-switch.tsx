import { useEffect, useId, useRef, useState } from "react";
import { Button } from "../button";
import { IconProxy } from "../icon-proxy";
import { probe } from "./probe";
import styles from "./index.module.css";

export type ServiceSwitchProps = {
  current: string;
  target: string;
  service: string;
  path: string | null;
  labels: { switchService: string; checking: string; unavailable: string; retry: string };
};

export function ServiceSwitch({ current, target, service, path, labels }: ServiceSwitchProps) {
  const [status, setStatus] = useState<"closed" | "checking" | "ready" | "offline">("closed");
  const trigger = useRef<HTMLButtonElement>(null);
  const request = useRef<AbortController | null>(null);
  const id = useId();
  const open = status !== "closed";

  useEffect(() => () => request.current?.abort(), []);

  function close() {
    request.current?.abort();
    setStatus("closed");
  }

  async function check(navigate: boolean) {
    request.current?.abort();
    if (path === null) {
      setStatus("offline");
      return;
    }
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
    setStatus(origin ? "ready" : "offline");
    if (origin && navigate) window.location.assign(origin + path);
  }

  return (
    <div
      className={styles.service}
      onMouseDown={event => {
        // Safari does not focus buttons on click. Keep focus inside the disclosure.
        if (event.target instanceof Element) event.target.closest("button")?.focus();
      }}
      onBlur={event => {
        if (!event.currentTarget.contains(event.relatedTarget)) close();
      }}
      onKeyDown={event => {
        if (event.key === "Escape" && open) {
          close();
          trigger.current?.focus();
        }
      }}
    >
      <button
        type="button"
        ref={trigger}
        className={styles.trigger}
        aria-label={labels.switchService + ": " + current}
        aria-expanded={open}
        aria-controls={id}
        onClick={() => open ? close() : void check(false)}
      >
        {current}
        <IconProxy name="chevron-down" size={16} />
      </button>
      <div id={id} hidden={!open} className={styles.choices}>
        <Button
          variant="tertiary"
          aria-disabled={status !== "ready"}
          onClick={() => { if (status === "ready") void check(true); }}
        >
          {target}
        </Button>
        <span role="status">
          {status === "checking" ? labels.checking : status === "offline" ? labels.unavailable : ""}
        </span>
        {status === "offline" && (
          <Button size="compact" variant="secondary" onClick={() => {
            trigger.current?.focus();
            void check(false);
          }}>
            {labels.retry}
          </Button>
        )}
      </div>
    </div>
  );
}
