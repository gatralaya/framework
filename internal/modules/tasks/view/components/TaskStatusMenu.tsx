import { Dropdown } from "../../../../components/dropdown";
import { t } from "../../../../modules/index/view/i18n";
import { TASK_STATUSES, TASK_STATUS_DOT, type TaskStatus } from "../types";

type Props = {
  taskID: string;
  taskTitle: string;
  status: TaskStatus;
  disabled: boolean;
  onChange: (status: TaskStatus) => void;
};

export function TaskStatusMenu({
  taskID,
  taskTitle,
  status,
  disabled,
  onChange,
}: Props) {
  const ariaLabel = t("tasks.move_status", { title: taskTitle });
  const options = TASK_STATUSES.map((value) => ({
    value,
    label: t(`tasks.status.short.${value}`),
  }));

  return (
    <Dropdown
      id={`task-status-menu-${taskID}`}
      ariaLabel={ariaLabel}
      value={status}
      options={options}
      onChange={onChange}
      disabled={disabled}
      renderTrigger={(option) => (
        <>
          <span
            aria-hidden="true"
            className={`h-1.5 w-1.5 shrink-0 rounded-full ${TASK_STATUS_DOT[status]}`}
          />
          <span className="truncate">{option?.label}</span>
        </>
      )}
      renderOption={(option) => (
        <>
          <span
            aria-hidden="true"
            className={`h-1.5 w-1.5 shrink-0 rounded-full ${TASK_STATUS_DOT[option.value]}`}
          />
          {option.label}
        </>
      )}
    />
  );
}
