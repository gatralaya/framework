import { Dropdown } from "../../../../components/dropdown";
import { t } from "../../../../modules/index/view/i18n";
import { TASK_STATUSES, TASK_STATUS_DOT, type TaskGroup, type TaskStatus } from "../types";

type Props = {
  taskID: string;
  idSuffix?: string;
  taskTitle: string;
  status: TaskStatus;
  groups?: TaskGroup[];
  disabled: boolean;
  triggerClassName?: string;
  onChange: (status: TaskStatus) => void;
};

export function TaskStatusMenu({
  taskID,
  idSuffix,
  taskTitle,
  status,
  groups = TASK_STATUSES.map((id, position) => ({
    id,
    name: id,
    position,
    is_done: id === "done",
    is_default: true,
    created_at: "",
    updated_at: "",
  })),
  disabled,
  triggerClassName,
  onChange,
}: Props) {
  const ariaLabel = t("tasks.move_status", { title: taskTitle });
  const options = groups.map((group) => ({
    value: group.id,
    label: group.is_default
      ? t(`tasks.status.short.${group.id}`)
      : group.name,
  }));

  return (
    <Dropdown
      id={`task-status-menu-${taskID}${idSuffix ? `-${idSuffix}` : ""}`}
      ariaLabel={ariaLabel}
      value={status}
      options={options}
      onChange={onChange}
      disabled={disabled}
      triggerClassName={triggerClassName}
      renderTrigger={(option) => (
        <>
          <span
            aria-hidden="true"
            className={`h-1.5 w-1.5 shrink-0 rounded-full ${TASK_STATUS_DOT[status] ?? "bg-slate-400"}`}
          />
          <span className="truncate">{option?.label}</span>
        </>
      )}
      renderOption={(option) => (
        <>
          <span
            aria-hidden="true"
            className={`h-1.5 w-1.5 shrink-0 rounded-full ${TASK_STATUS_DOT[option.value] ?? "bg-slate-400"}`}
          />
          {option.label}
        </>
      )}
    />
  );
}
