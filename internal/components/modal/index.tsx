import {
  useEffect,
  useId,
  useRef,
  type MouseEvent,
  type ReactNode,
} from "react";
import { CloseButton } from "../close-button";

type ModalProps = {
  open: boolean;
  title: string;
  size?: "default" | "wide";
  layout?: "default" | "task-main";
  /** Elemen penanda di kiri judul dan deskripsi (mis. avatar). */
  leading?: ReactNode;
  titleAction?: ReactNode;
  description?: ReactNode;
  closeLabel: string;
  closeDisabled?: boolean;
  onClose: () => void;
  children: ReactNode;
};

export function Modal({
  open,
  title,
  size = "default",
  layout = "default",
  leading,
  titleAction,
  description,
  closeLabel,
  closeDisabled = false,
  onClose,
  children,
}: ModalProps) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const ignoreCloseEvent = useRef(false);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!open || !dialog || layout !== "task-main") return;

    const clearDesktopGeometry = () => {
      dialog.style.removeProperty("left");
      dialog.style.removeProperty("right");
      dialog.style.removeProperty("top");
      dialog.style.removeProperty("bottom");
      dialog.style.removeProperty("width");
      dialog.style.removeProperty("height");
      dialog.style.removeProperty("margin");
      dialog.style.removeProperty("max-width");
      dialog.style.removeProperty("max-height");
    };

    const isDesktop = () =>
      typeof window.matchMedia !== "function" ||
      window.matchMedia("(min-width: 640px)").matches;

    const updateGeometry = () => {
      if (!isDesktop()) {
        clearDesktopGeometry();
        return;
      }

      const main =
        document.querySelector<HTMLElement>('[data-app-shell-main="true"]') ??
        dialog.closest("section");
      if (!(main instanceof HTMLElement)) return;

      const rect = main.getBoundingClientRect();
      if (rect.width <= 0) return;

      dialog.style.left = `${rect.left}px`;
      dialog.style.right = "auto";
      dialog.style.top = "1.5rem";
      dialog.style.bottom = "auto";
      dialog.style.width = `${rect.width}px`;
      dialog.style.height = "calc(100dvh - 3rem)";
      dialog.style.margin = "0";
      dialog.style.maxWidth = "none";
      dialog.style.maxHeight = "calc(100dvh - 3rem)";
    };

    updateGeometry();
    window.addEventListener("resize", updateGeometry);

    const main =
      document.querySelector<HTMLElement>('[data-app-shell-main="true"]') ??
      dialog.closest("section");
    const observer =
      typeof ResizeObserver !== "undefined" && main instanceof HTMLElement
        ? new ResizeObserver(updateGeometry)
        : null;
    if (main instanceof HTMLElement) observer?.observe(main);

    return () => {
      window.removeEventListener("resize", updateGeometry);
      observer?.disconnect();
      clearDesktopGeometry();
    };
  }, [open, layout]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    // Polyfill fallback untuk jsdom yang tidak menyediakan showModal/close.

    if (open && !dialog.open) {
      if (typeof dialog.showModal === "function") {
        dialog.showModal();
      } else {
        dialog.setAttribute("open", "");
      }
    } else if (!open && dialog.open) {
      ignoreCloseEvent.current = true;
      if (typeof dialog.close === "function") {
        dialog.close();
      } else {
        dialog.removeAttribute("open");
      }
    }
  }, [open]);

  const requestClose = () => {
    if (!closeDisabled) onClose();
  };

  const handleClose = () => {
    if (ignoreCloseEvent.current) {
      ignoreCloseEvent.current = false;
      return;
    }
    onClose();
  };

  const handleBackdropClick = (event: MouseEvent<HTMLDialogElement>) => {
    if (closeDisabled || event.target !== event.currentTarget) return;
    const bounds = event.currentTarget.getBoundingClientRect();
    const outside =
      event.clientX < bounds.left ||
      event.clientX > bounds.right ||
      event.clientY < bounds.top ||
      event.clientY > bounds.bottom;
    if (outside) requestClose();
  };

  const widthClass =
    layout === "task-main"
      ? "sm:max-w-none"
      : size === "wide"
        ? "sm:max-w-2xl"
        : "sm:max-w-lg";
  const taskLayoutClass =
    layout === "task-main"
      ? "h-[90dvh] sm:h-[calc(100dvh-3rem)]"
      : "";
  const taskInnerClass =
    layout === "task-main"
      ? "h-full max-h-[90dvh] sm:max-h-[calc(100dvh-3rem)]"
      : "max-h-[90dvh] sm:max-h-[calc(100dvh-3rem)]";

  return (
    <dialog
      ref={dialogRef}
      aria-modal="true"
      aria-labelledby={titleId}
      onCancel={(event) => {
        if (closeDisabled) event.preventDefault();
      }}
      onClose={handleClose}
      onClick={handleBackdropClick}
      className={`fixed inset-x-0 bottom-0 top-auto m-0 max-h-[90dvh] w-full max-w-none overflow-hidden rounded-t-2xl border border-slate-200 bg-white p-0 text-slate-900 shadow-2xl backdrop:bg-slate-950/60 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-100 sm:inset-0 sm:m-auto sm:max-h-[calc(100dvh-3rem)] sm:w-[calc(100%-3rem)] ${widthClass} ${taskLayoutClass} sm:rounded-none`}
    >
      <div className={`flex flex-col ${taskInnerClass}`}>
        <header className="shrink-0 border-b border-slate-200 px-4 pb-3 pt-2 dark:border-slate-800 sm:px-5 sm:py-4">
          <div className="mx-auto mb-2.5 h-1 w-10 rounded-full bg-slate-300 dark:bg-slate-700 sm:hidden" />
          <div className="flex items-start justify-between gap-4">
            <div className="flex min-w-0 flex-1 items-start gap-3">
              {leading && <div className="shrink-0 pt-0.5">{leading}</div>}
              <div className="flex min-w-0 flex-1 flex-col">
                <div className="flex min-w-0 items-start gap-2">
                  <h2
                    id={titleId}
                    className="min-w-0 flex-1 break-words text-base font-semibold"
                  >
                    {title}
                  </h2>
                  {titleAction}
                </div>
                {description && (
                  <div className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                    {description}
                  </div>
                )}
              </div>
            </div>
            <CloseButton
              aria-label={closeLabel}
              disabled={closeDisabled}
              onClick={requestClose}
              className="text-slate-400 hover:text-slate-700 dark:hover:text-white"
            />
          </div>
        </header>
        <div className="min-h-0 flex-1 overflow-y-auto">{children}</div>
      </div>
    </dialog>
  );
}
