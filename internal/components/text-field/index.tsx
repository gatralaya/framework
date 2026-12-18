import type {
  InputHTMLAttributes,
  Ref,
  TextareaHTMLAttributes,
} from "react";

type CommonProps = {
  id: string;
  label: string;
  hideLabel?: boolean;
  className?: string;
  controlClassName?: string;
};

type InputFieldProps = CommonProps &
  Omit<InputHTMLAttributes<HTMLInputElement>, "id" | "className" | "type"> & {
    as?: "input";
    type?: InputHTMLAttributes<HTMLInputElement>["type"];
  };

type TextareaFieldProps = CommonProps &
  Omit<TextareaHTMLAttributes<HTMLTextAreaElement>, "id" | "className"> & {
    as: "textarea";
    textareaRef?: Ref<HTMLTextAreaElement>;
  };

type TextFieldProps = InputFieldProps | TextareaFieldProps;

const CONTROL_CLASSES =
  "input rounded transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60 dark:focus-visible:ring-offset-slate-950";

export function TextField(props: TextFieldProps) {
  if (props.as === "textarea") {
    const {
      id,
      label,
      hideLabel,
      className,
      controlClassName,
      textareaRef,
      as: _as,
      ...fieldProps
    } = props;
    return (
      <div className={className}>
        <label
          htmlFor={id}
          className={
            hideLabel
              ? "sr-only"
              : "mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
          }
        >
          {label}
        </label>
        <textarea
          id={id}
          ref={textareaRef}
          className={`${CONTROL_CLASSES}${controlClassName ? ` ${controlClassName}` : ""}`}
          {...fieldProps}
        />
      </div>
    );
  }

  const {
    id,
    label,
    hideLabel,
    className,
    controlClassName,
    as: _as,
    type = "text",
    ...fieldProps
  } = props;
  return (
    <div className={className}>
      <label
        htmlFor={id}
        className={
          hideLabel
            ? "sr-only"
            : "mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
        }
      >
        {label}
      </label>
      <input
        id={id}
        type={type}
        className={`${CONTROL_CLASSES}${controlClassName ? ` ${controlClassName}` : ""}`}
        {...fieldProps}
      />
    </div>
  );
}
