import type { FormEventHandler, ReactNode } from "react";
import { Button } from "../button";

type CrudFormProps = {
  ariaLabel: string;
  onSubmit: FormEventHandler<HTMLFormElement>;
  busy?: boolean;
  error?: string;
  submitLabel: string;
  submitDisabled?: boolean;
  submitClassName?: string;
  cancelLabel?: string;
  cancelClassName?: string;
  onCancel?: () => void;
  extraActions?: ReactNode;
  className?: string;
  actionsClassName?: string;
  children: ReactNode;
};

export function CrudForm({
  ariaLabel,
  onSubmit,
  busy = false,
  error,
  submitLabel,
  submitDisabled = false,
  submitClassName,
  cancelLabel,
  cancelClassName,
  onCancel,
  extraActions,
  className,
  actionsClassName = "flex flex-wrap items-center justify-end gap-2",
  children,
}: CrudFormProps) {
  return (
    <form
      aria-label={ariaLabel}
      aria-busy={busy}
      onSubmit={onSubmit}
      className={className}
    >
      {error && (
        <p role="alert" className="col-span-full mb-2 w-full text-sm text-red-600 dark:text-red-400">
          {error}
        </p>
      )}
      {children}
      <div className={actionsClassName}>
        <Button
          type="submit"
          disabled={busy || submitDisabled}
          className={submitClassName}
        >
          {submitLabel}
        </Button>
        {onCancel && cancelLabel && (
          <Button
            type="button"
            variant="secondary"
            disabled={busy}
            onClick={onCancel}
            className={cancelClassName}
          >
            {cancelLabel}
          </Button>
        )}
        {extraActions}
      </div>
    </form>
  );
}

type CrudCollectionStateProps = {
  loading: boolean;
  loadingLabel?: string;
  loadingContent: ReactNode;
  error?: string;
  errorContent?: ReactNode;
  empty: boolean;
  emptyContent: ReactNode;
  children?: ReactNode;
};

export function CrudCollectionState({
  loading,
  loadingLabel,
  loadingContent,
  error,
  errorContent,
  empty,
  emptyContent,
  children,
}: CrudCollectionStateProps) {
  if (loading) {
    return (
      <div role="status" aria-label={loadingLabel} aria-busy="true">
        {loadingContent}
      </div>
    );
  }
  if (error) {
    return (
      <div role="alert" className="text-sm text-red-600 dark:text-red-400">
        {errorContent ?? error}
      </div>
    );
  }
  if (empty) {
    return <div role="status">{emptyContent}</div>;
  }
  return children ?? null;
}
