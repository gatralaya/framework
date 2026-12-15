import { t } from "../../../../modules/app/view/i18n";

export function TaskHeader() {
  return (
    <div className="mb-3">
      <h2 className="text-lg font-semibold tracking-tight">
        {t("tasks.header")}
      </h2>
    </div>
  );
}
