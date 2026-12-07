import { useEffect, useState, type FormEvent } from "react";
import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { Dropdown } from "../../../../components/dropdown";
import type { ArchiveSettings } from "../types";

type Props = {
  settings: ArchiveSettings;
  busy: boolean;
  onSaveSettings: (days: number) => Promise<void>;
};

const RETENTION_PRESETS = ["7", "14", "28"] as const;
type RetentionChoice = (typeof RETENTION_PRESETS)[number] | "custom";

function retentionChoice(days: number): RetentionChoice {
  const value = String(days);
  return RETENTION_PRESETS.find((preset) => preset === value) ?? "custom";
}

// ArchiveRetentionForm adalah kontrol "arsipkan task selesai setelah" yang
// ditampilkan sebaris dengan tab tampilan, di ujung kanan.
export function ArchiveRetentionForm({ settings, busy, onSaveSettings }: Props) {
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
    setDays(String(settings.archive_after_days));
    setChoice(retentionChoice(settings.archive_after_days));
  }, [settings.archive_after_days]);

  const saveSettings = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!Number.isInteger(parsedDays) || parsedDays < 1) return;
    await onSaveSettings(parsedDays);
  };

  return (
    <form
      onSubmit={saveSettings}
      className="ml-auto flex flex-wrap items-center gap-x-2 gap-y-1 border border-slate-200 bg-white px-2.5 py-1.5 dark:border-slate-800 dark:bg-slate-950"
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
          disabled={busy}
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
                disabled={busy}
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
  );
}
