import { useEffect, useState, type FormEvent } from "react";
import { t, getLang } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { CloseButton } from "../../../../components/close-button";
import { Dropdown } from "../../../../components/dropdown";
import type { ArchiveSettings, TaskItem } from "../types";
import { TaskLoadingSkeleton } from "./TaskLoadingSkeleton";

type Props = {
  items: TaskItem[];
  settings: ArchiveSettings;
  loading: boolean;
  busy: boolean;
  onSaveSettings: (days: number) => Promise<void>;
  onRestore: (item: TaskItem) => void;
  onDelete: (id: string) => void;
};

const RETENTION_PRESETS = ["7", "14", "28"] as const;
type RetentionChoice = (typeof RETENTION_PRESETS)[number] | "custom";

function retentionChoice(days: number): RetentionChoice {
  const value = String(days);
  return RETENTION_PRESETS.find((preset) => preset === value) ?? "custom";
}

function formatArchivedAt(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}

export function TaskArchive({
  items,
  settings,
  loading,
  busy,
  onSaveSettings,
  onRestore,
  onDelete,
}: Props) {
  const [days, setDays] = useState(String(settings.archive_after_days));
  const [choice, setChoice] = useState(() =>
    retentionChoice(settings.archive_after_days),
  );
  const parsedDays = Number(days);
  const retentionOptions = [
    ...RETENTION_PRESETS.map((preset) => ({ value: preset, label: preset })),
    { value: "custom" as const, label: t("tasks.archive.custom") },
  ];

  useEffect(() => {
    const savedDays = String(settings.archive_after_days);
    setDays(savedDays);
    setChoice(retentionChoice(settings.archive_after_days));
  }, [settings.archive_after_days]);

  if (loading) {
    return <TaskLoadingSkeleton view="archive" />;
  }

  const saveSettings = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!Number.isInteger(parsedDays) || parsedDays < 1) return;
    await onSaveSettings(parsedDays);
  };

  return (
    <div className="space-y-2.5">
      <section className="border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950">
        <form
          onSubmit={saveSettings}
          className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-2.5 py-1.5 sm:px-3"
        >
          <label
            htmlFor="tasks-archive-retention"
            className="text-xs font-medium text-slate-700 dark:text-slate-200"
          >
            {t("tasks.archive.retention_label")}
          </label>
          <div className="flex items-center gap-1.5">
            <Dropdown
              id="tasks-archive-retention"
              ariaLabel={t("tasks.archive.retention_label")}
              value={choice}
              options={retentionOptions}
              onChange={(value) => {
                setChoice(value);
                if (value !== "custom") setDays(value);
              }}
              disabled={busy || loading}
              customValue="custom"
              align="right"
              customInput={
                choice === "custom" && (
                  <input
                    type="number"
                    min="1"
                    step="1"
                    required
                    aria-label={t("tasks.archive.custom_days_aria")}
                    value={days}
                    onChange={(event) => setDays(event.target.value)}
                    disabled={busy || loading}
                    className="h-7 w-16 border border-slate-300 bg-white px-1.5 text-xs text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                  />
                )
              }
            />
            <span className="text-xs text-slate-500 dark:text-slate-400">
              {t("tasks.archive.days")}
            </span>
            <Button
              type="submit"
              variant="bare"
              disabled={
                busy ||
                loading ||
                !Number.isInteger(parsedDays) ||
                parsedDays < 1 ||
                parsedDays === settings.archive_after_days
              }
              className="h-7 border border-slate-200 px-2 text-xs font-medium text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-900"
            >
              {t("tasks.archive.save_settings")}
            </Button>
          </div>
        </form>
      </section>

      {items.length === 0 ? (
        <p className="border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-400">
          {t("tasks.archive.empty")}
        </p>
      ) : (
        <div className="border border-slate-200 dark:border-slate-800">
          {items.map((item, index) => (
            <article
              key={item.id}
              className={`flex flex-wrap items-center justify-between gap-2 bg-white px-2.5 py-1.5 dark:bg-slate-950 sm:px-3 ${
                index < items.length - 1
                  ? "border-b border-slate-100 dark:border-slate-800/70"
                  : ""
              }`}
            >
              <div className="min-w-0 flex-1">
                <div className="flex min-w-0 flex-wrap items-baseline gap-x-2">
                  <h3 className="break-words text-sm font-medium leading-5 text-slate-800 dark:text-slate-100">
                    {item.title}
                  </h3>
                  {item.archived_at && (
                    <time
                      dateTime={item.archived_at}
                      className="shrink-0 text-[11px] leading-4 text-slate-400 dark:text-slate-500"
                    >
                      {t("tasks.archive.archived_at", {
                        date: formatArchivedAt(item.archived_at),
                      })}
                    </time>
                  )}
                </div>
                {item.details && (
                  <p className="mt-0.5 line-clamp-1 whitespace-pre-wrap text-xs leading-4 text-slate-500 dark:text-slate-400">
                    {item.details}
                  </p>
                )}
              </div>
              <div className="flex shrink-0 items-center gap-1">
                <Button
                  variant="bare"
                  disabled={busy}
                  onClick={() => onRestore(item)}
                  aria-label={t("tasks.archive.restore_task", {
                    title: item.title,
                  })}
                  className="h-7 px-2 text-xs font-medium text-slate-600 hover:bg-slate-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-300 dark:hover:bg-slate-900"
                >
                  {t("tasks.archive.restore")}
                </Button>
                <CloseButton
                  disabled={busy}
                  onClick={() => onDelete(item.id)}
                  aria-label={t("tasks.delete_aria", { title: item.title })}
                  className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
                />
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}
