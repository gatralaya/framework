import { useEffect, useState } from "react";
import { t } from "../../../../modules/index/view/i18n";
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

  const saveSettings = async () => {
    if (!Number.isInteger(parsedDays) || parsedDays < 1) return;
    if (parsedDays === settings.archive_after_days) return;
    await onSaveSettings(parsedDays);
  };

  return (
    <div
      className="ml-auto hidden flex-wrap items-center gap-x-2 gap-y-1 bg-white py-1.5 sm:flex dark:bg-slate-950"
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
            if (value !== "custom") {
              setDays(value);
              const nextDays = Number(value);
              if (nextDays !== settings.archive_after_days) {
                void onSaveSettings(nextDays);
              }
            }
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
                onBlur={() => void saveSettings()}
                onKeyDown={(event) => {
                  if (event.key === "Enter") event.currentTarget.blur();
                }}
                disabled={busy}
                className="h-7 w-16 border border-slate-300 bg-white px-1.5 text-xs text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
            )
          }
        />
        <span className="text-xs text-slate-500 dark:text-slate-400">
          {t("tasks.archive.days")}
        </span>
      </div>
    </div>
  );
}

export function MobileArchiveRetentionMenu({
  settings,
  busy,
  onSaveSettings,
}: Props) {
  const [days, setDays] = useState(String(settings.archive_after_days));
  const [choice, setChoice] = useState(() =>
    retentionChoice(settings.archive_after_days),
  );
  const parsedDays = Number(days);

  useEffect(() => {
    setDays(String(settings.archive_after_days));
    setChoice(retentionChoice(settings.archive_after_days));
  }, [settings.archive_after_days]);

  const retentionOptions = [
    ...RETENTION_PRESETS.map((preset) => ({
      value: preset,
      label: `${preset} ${t("tasks.archive.days")}`,
    })),
    { value: "custom" as const, label: t("tasks.archive.custom") },
  ];

  return (
    <Dropdown
      id="tasks-archive-retention-mobile"
      ariaLabel={t("tasks.archive.retention_label")}
      value={choice}
      options={retentionOptions}
      onChange={(value) => {
        setChoice(value);
        if (value !== "custom") {
          setDays(value);
          void onSaveSettings(Number(value));
        }
      }}
      disabled={busy}
      customValue="custom"
      align="right"
      hideCaret
      menuHeader={t("tasks.archive.retention_label")}
      menuClassName="w-52"
      triggerClassName="h-9 w-9 justify-center border-slate-300 p-0 text-lg font-bold sm:hidden"
      renderTrigger={() => (
        <span aria-hidden="true" className="tracking-[0.12em]">
          •••
        </span>
      )}
      customInput={
        choice === "custom" && (
          <div className="flex w-full items-center gap-2">
            <input
              type="number"
              min="1"
              step="1"
              required
              aria-label={t("tasks.archive.custom_days_aria")}
              value={days}
              onChange={(event) => setDays(event.target.value)}
              onBlur={() => {
                if (
                  Number.isInteger(parsedDays) &&
                  parsedDays >= 1 &&
                  parsedDays !== settings.archive_after_days
                ) {
                  void onSaveSettings(parsedDays);
                }
              }}
              onKeyDown={(event) => {
                if (event.key === "Enter") event.currentTarget.blur();
              }}
              disabled={busy}
              className="h-7 w-16 border border-slate-300 bg-white px-1.5 text-xs text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
            />
            <span className="text-xs text-slate-500 dark:text-slate-400">
              {t("tasks.archive.days")}
            </span>
          </div>
        )
      }
    />
  );
}
