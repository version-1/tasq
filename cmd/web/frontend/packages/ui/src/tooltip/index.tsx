import { useEffect, useId, useState, type ReactNode } from "react";
import styles from "./index.module.css";

type TooltipProps = {
  content?: string;
  children: (descriptionId: string | undefined, anchor: (target: ReactNode) => ReactNode) => ReactNode;
};

export function Tooltip({ content, children }: TooltipProps) {
  const id = useId();
  const [hovered, setHovered] = useState(false);
  const [focused, setFocused] = useState(false);
  const [dismissed, setDismissed] = useState(false);
  const visible = !!content && (hovered || focused) && !dismissed;

  useEffect(() => {
    if (!visible) return;
    function dismiss(event: KeyboardEvent) {
      if (event.key === "Escape") setDismissed(true);
    }
    document.addEventListener("keydown", dismiss);
    return () => document.removeEventListener("keydown", dismiss);
  }, [visible]);

  const anchor = (target: ReactNode) => (
    <span className={styles.anchor}>
      {target}
      {content && <span className={styles.tip} hidden={!visible} id={id} role="tooltip">{content}</span>}
    </span>
  );

  return (
    <span
      className={styles.trigger}
      onMouseEnter={() => { setHovered(true); setDismissed(false); }}
      onMouseLeave={() => setHovered(false)}
      onFocus={() => { setFocused(true); setDismissed(false); }}
      onBlur={() => setFocused(false)}
    >
      {children(content ? id : undefined, anchor)}
    </span>
  );
}
