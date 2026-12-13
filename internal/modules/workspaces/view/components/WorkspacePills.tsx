import { t } from "../../../index/view/i18n";

type Props = {
  workspaces: Array<{
    id: string;
    name: string;
    type: "personal" | "shared";
  }>;
  active?: {
    id: string;
    name: string;
    type: "personal" | "shared";
  };
  onSelect: (workspaceID: string) => void;
};

// WorkspacePills menampilkan seluruh workspace sebagai pil navigasi.
// Pembuatan dan pengelolaan workspace tetap berada di halaman /workspaces.
export function WorkspacePills({ workspaces, active, onSelect }: Props) {
  if (workspaces.length === 0) return null;

  return (
    <div
      role="group"
      aria-label={t("tasks.workspace.label")}
      className="ml-auto flex min-w-0 flex-1 items-center justify-end gap-1.5 overflow-x-auto"
    >
      {workspaces.map((workspace) => {
        const isActive = workspace.id === active?.id;
        const label =
          workspace.type === "personal"
            ? t("tasks.workspace.personal")
            : workspace.name;
        return (
          <button
            key={workspace.id}
            type="button"
            aria-current={isActive ? "true" : undefined}
            title={workspace.name}
            onClick={() => onSelect(workspace.id)}
            className={
              isActive
                ? "shrink-0 whitespace-nowrap bg-gradient-to-r from-sky-500 to-indigo-600 px-2 py-1 text-[11px] font-medium text-white shadow-sm shadow-indigo-500/25"
                : "shrink-0 whitespace-nowrap border border-slate-200 bg-white/70 px-2 py-1 text-[11px] font-medium text-slate-600 transition hover:text-slate-900 dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300 dark:hover:text-white"
            }
          >
            {label}
          </button>
        );
      })}
    </div>
  );
}
