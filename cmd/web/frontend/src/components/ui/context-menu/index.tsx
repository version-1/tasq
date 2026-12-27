import { useEffect, useRef, type ReactNode, type RefObject } from "react";
import styles from "./index.module.css";

type ContextMenuTriggerProps = {
  "aria-controls"?: string;
  "aria-expanded": boolean;
  "aria-haspopup": "menu";
  onClick: () => void;
};

type ContextMenuProps = {
  boundaryRef?: RefObject<HTMLElement | null>;
  children: ReactNode;
  id: string;
  isOpen: boolean;
  label: string;
  onOpenChange: (isOpen: boolean) => void;
  placement?: "bottom-end" | "bottom-start";
  trigger: (props: ContextMenuTriggerProps) => ReactNode;
};

export function ContextMenu({
  boundaryRef,
  children,
  id,
  isOpen,
  label,
  onOpenChange,
  placement = "bottom-end",
  trigger,
}: ContextMenuProps) {
  const rootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!isOpen) {
      return;
    }

    function closeMenuOnOutsidePointerDown(event: PointerEvent) {
      const boundary = boundaryRef?.current ?? rootRef.current;
      if (!boundary || !(event.target instanceof Node) || boundary.contains(event.target)) {
        return;
      }
      onOpenChange(false);
    }

    document.addEventListener("pointerdown", closeMenuOnOutsidePointerDown);
    return () => {
      document.removeEventListener("pointerdown", closeMenuOnOutsidePointerDown);
    };
  }, [boundaryRef, isOpen, onOpenChange]);

  return (
    <div className={styles.root} ref={rootRef}>
      {trigger({
        "aria-controls": isOpen ? id : undefined,
        "aria-expanded": isOpen,
        "aria-haspopup": "menu",
        onClick: () => onOpenChange(!isOpen),
      })}
      {isOpen ? (
        <div
          aria-label={label}
          className={[styles.menu, styles[placement]].join(" ")}
          id={id}
          role="menu"
        >
          {children}
        </div>
      ) : null}
    </div>
  );
}

export function ContextMenuGroupLabel({ children }: { children: ReactNode }) {
  return <div className={styles.groupLabel}>{children}</div>;
}

export function ContextMenuItem({
  children,
  checked,
  disabledReasonId,
  disabled = false,
  icon,
  label,
  onSelect,
  trailingIcon,
  title,
  variant = "default",
}: {
  children: ReactNode;
  checked?: boolean;
  disabledReasonId?: string;
  disabled?: boolean;
  icon?: ReactNode;
  label?: string;
  onSelect?: () => void;
  trailingIcon?: ReactNode;
  title?: string;
  variant?: "default" | "danger";
}) {
  return (
    <button
      aria-checked={checked}
      aria-disabled={disabledReasonId ? true : undefined}
      aria-describedby={disabledReasonId}
      aria-label={label}
      className={[styles.item, variant === "danger" ? styles.dangerItem : ""]
        .filter(Boolean)
        .join(" ")}
      disabled={disabled}
      role={checked === undefined ? "menuitem" : "menuitemcheckbox"}
      title={title}
      type="button"
      onClick={disabledReasonId ? undefined : onSelect}
    >
      {icon ? <span className={styles.itemIcon}>{icon}</span> : null}
      {children}
      {trailingIcon ? <span className={styles.trailingIcon}>{trailingIcon}</span> : null}
    </button>
  );
}

export function ContextMenuSeparator() {
  return <div className={styles.separator} role="separator" />;
}

export function ContextMenuHelp({ children }: { children: ReactNode }) {
  return <p className={styles.help}>{children}</p>;
}
