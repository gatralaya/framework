import {
  useEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";

export type DropdownOption<T extends string = string> = {
  value: T;
  label: string;
};

type Props<T extends string> = {
  id: string;
  ariaLabel: string;
  value: T;
  options: DropdownOption<T>[];
  onChange: (value: T) => void;
  disabled?: boolean;
  showCaretOnHover?: boolean;
  customValue?: T;
  customInput?: ReactNode;
  align?: "left" | "right";
  renderTrigger?: (option: DropdownOption<T> | undefined) => ReactNode;
  renderOption?: (
    option: DropdownOption<T>,
    selected: boolean,
  ) => ReactNode;
  triggerClassName?: string;
  menuClassName?: string;
  hideCaret?: boolean;
  menuHeader?: ReactNode;
};

export function Dropdown<T extends string>({
  id,
  ariaLabel,
  value,
  options,
  onChange,
  disabled = false,
  showCaretOnHover = false,
  customValue,
  customInput,
  align = "left",
  renderTrigger,
  renderOption,
  triggerClassName,
  menuClassName,
  hideCaret = false,
  menuHeader,
}: Props<T>) {
  const [open, setOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);
  const menuID = `${id}-menu`;
  const selectedOption = options.find((option) => option.value === value);
  const hasCustomInput = Boolean(customInput);
  const alignmentClass = align === "right" ? "right-0" : "left-0";
  const optionAlignmentClass =
    align === "right" ? "justify-end text-right" : "text-left";

  useEffect(() => {
    if (!open) return;
    if (customValue === value && hasCustomInput) {
      menuRef.current?.querySelector<HTMLInputElement>("input")?.focus();
    } else {
      menuRef.current
        ?.querySelector<HTMLButtonElement>('[aria-checked="true"]')
        ?.focus();
    }
  }, [customValue, hasCustomInput, open, value]);

  useEffect(() => {
    if (!open) return;
    const closeOnOutsideClick = (event: PointerEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", closeOnOutsideClick);
    return () => document.removeEventListener("pointerdown", closeOnOutsideClick);
  }, [open]);

  const moveFocus = (event: KeyboardEvent<HTMLDivElement>) => {
    if (
      event.target instanceof HTMLInputElement &&
      ["ArrowDown", "ArrowUp"].includes(event.key)
    ) {
      return;
    }
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    const items = Array.from(
      menuRef.current?.querySelectorAll<HTMLButtonElement>(
        '[role="menuitemradio"]',
      ) ?? [],
    );
    if (items.length === 0) return;
    const currentIndex = items.indexOf(
      document.activeElement as HTMLButtonElement,
    );
    const nextIndex =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? items.length - 1
          : (currentIndex + (event.key === "ArrowDown" ? 1 : -1) + items.length) %
            items.length;
    items[nextIndex]?.focus();
  };

  return (
    <div ref={containerRef} className="relative min-w-0">
      <button
        ref={triggerRef}
        id={id}
        type="button"
        aria-label={ariaLabel}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuID}
        disabled={disabled}
        onClick={() => setOpen((current) => !current)}
        onKeyDown={(event) => {
          if (event.key === "ArrowDown") {
            event.preventDefault();
            setOpen(true);
          }
        }}
        className={`inline-flex max-w-full items-center gap-1.5 border border-slate-200 px-1.5 py-1 text-xs text-slate-700 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-800${showCaretOnHover ? " group" : ""}${triggerClassName ? ` ${triggerClassName}` : ""}`}
      >
        {renderTrigger ? renderTrigger(selectedOption) : selectedOption?.label}
        {!hideCaret && (
          <svg
            aria-hidden="true"
            viewBox="0 0 16 16"
            className={`h-3 w-3 shrink-0${showCaretOnHover ? " opacity-0 transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100" : ""}`}
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
          >
            <path d="m4 6 4 4 4-4" />
          </svg>
        )}
      </button>
      <div
        ref={menuRef}
        id={menuID}
        role="menu"
        aria-label={ariaLabel}
        hidden={!open}
        onKeyDown={(event) => {
          if (event.key === "Escape") {
            event.preventDefault();
            setOpen(false);
            triggerRef.current?.focus();
            return;
          }
          moveFocus(event);
        }}
        className={`absolute ${alignmentClass} top-full z-[70] mt-1 min-w-32 overflow-hidden border border-slate-200 bg-white py-1 shadow-lg dark:border-slate-700 dark:bg-slate-900${menuClassName ? ` ${menuClassName}` : ""}`}
      >
        {menuHeader && (
          <div className="border-b border-slate-200 px-2.5 py-2 text-[11px] font-medium leading-4 text-slate-600 dark:border-slate-700 dark:text-slate-300">
            {menuHeader}
          </div>
        )}
        {options.map((option) => {
          const selected = value === option.value;
          return (
            <button
              key={option.value}
              type="button"
              role="menuitemradio"
              aria-checked={selected}
              onClick={() => {
                if (!selected) onChange(option.value);
                if (option.value === customValue) {
                  setOpen(true);
                  return;
                }
                setOpen(false);
                triggerRef.current?.focus();
              }}
              className={`flex w-full items-center gap-2 px-2.5 py-1.5 text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-indigo-500 ${optionAlignmentClass} ${
                selected
                  ? "bg-slate-100 font-medium text-slate-900 dark:bg-slate-800 dark:text-white"
                  : "text-slate-600 hover:bg-slate-50 dark:text-slate-300 dark:hover:bg-slate-800"
              }`}
            >
              {renderOption ? renderOption(option, selected) : option.label}
            </button>
          );
        })}
        {open && value === customValue && hasCustomInput && (
          <div
            className={`flex border-t border-slate-200 px-2.5 py-2 dark:border-slate-700 ${
              align === "right" ? "justify-end" : ""
            }`}
          >
            {customInput}
          </div>
        )}
      </div>
    </div>
  );
}
