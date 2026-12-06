import { t } from "../../../../modules/index/view/i18n";

export function TaskHeader() {
  return (
    <div className="mb-4">
      <h2 className="text-xl font-semibold tracking-tight">
        {t("tasks.header")}
      </h2>
    </div>
  );
}
