import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";

type Props = {
  onLogout: () => void;
};

export function TaskHeader({ onLogout }: Props) {
  return (
    <div className="mb-5 flex items-center justify-between">
      <h2 className="text-xl font-semibold tracking-tight">
        {t("tasks.header")}
      </h2>
      <Button
        variant="secondary"
        onClick={onLogout}
        className="px-3 py-1.5 text-sm text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
      >
        {t("tasks.logout")}
      </Button>
    </div>
  );
}
