import { t } from "../../../../modules/app/view/i18n";

type Props = {
  email?: string;
  size?: number;
};

export function AssigneeAvatar({ email, size = 20 }: Props) {
  const label = email ?? t("tasks.assignment.none");

  return (
    <span
      role="img"
      aria-label={label}
      title={label}
      style={{ width: size, height: size, fontSize: Math.round(size * 0.45) }}
      className={`flex shrink-0 items-center justify-center rounded-full font-bold leading-none ${
        email
          ? "bg-gradient-to-br from-sky-500 to-indigo-600 text-white"
          : "bg-slate-200 text-slate-500 dark:bg-slate-700 dark:text-slate-300"
      }`}
    >
      {email ? (
        email.charAt(0).toUpperCase()
      ) : (
        <svg
          aria-hidden="true"
          viewBox="0 0 16 16"
          className="h-3.5 w-3.5"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.4"
        >
          <circle cx="8" cy="5" r="2.5" />
          <path d="M3.5 13c.3-2.2 2.1-3.5 4.5-3.5s4.2 1.3 4.5 3.5" />
        </svg>
      )}
    </span>
  );
}
