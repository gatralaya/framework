import {
  useEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent,
  type PointerEvent,
  type ReactNode,
} from "react";
import { IconChevronDown, IconChevronUp, IconPlus } from "@tabler/icons-react";
import { t, getLang } from "../../../app/view/i18n";
import { Dropdown } from "../../../../components/dropdown";
import { TASK_STATUS_DOT } from "../../../tasks/view/types";
import type { Sprint, SprintTask } from "../plan_types";
import {
  barStyle,
  calculateTimeline,
  DAY_MS,
  dependencyEdges,
  timelinePosition,
  validInterval,
  type TimelineScale,
  type Timeline,
} from "../plan_gantt";

const ROW_HEIGHT = 48;
const LABEL_WIDTH = 240;
const HEADER_HEIGHT = 40;

type Props = {
  sprints: Sprint[];
  tasks: SprintTask[];
  username: string;
  workspaceID: string;
  busy: boolean;
  onMoveTask: (
    task: SprintTask,
    deltaPeriods: number,
    unit: Timeline["unit"],
    customDays: number,
  ) => void | Promise<void>;
  onMoveSprint: (
    sprint: Sprint,
    deltaPeriods: number,
    unit: Timeline["unit"],
    customDays: number,
  ) => void | Promise<void>;
  onResizeTask: (
    task: SprintTask,
    edge: "start" | "end",
    deltaPeriods: number,
    unit: Timeline["unit"],
    customDays: number,
  ) => void | Promise<void>;
  onResizeSprint: (
    sprint: Sprint,
    edge: "start" | "end",
    deltaPeriods: number,
    unit: Timeline["unit"],
    customDays: number,
  ) => void | Promise<void>;
  onSetTaskSchedule: (
    task: SprintTask,
    startDate: string,
    endDate: string,
  ) => void | Promise<void>;
  onSetSprintSchedule: (
    sprint: Sprint,
    startDate: string,
    endDate: string,
  ) => void | Promise<void>;
  onCreateTask?: (sprint: Sprint) => void;
  onMoveTaskToSprint?: (
    task: SprintTask,
    sprintID: string,
  ) => void | Promise<void>;
};

function formatDate(value: string | null | undefined) {
  const date = value ? new Date(value) : null;
  if (!date || Number.isNaN(date.getTime())) {
    return t("plan.date_unavailable");
  }
  return date.toLocaleDateString();
}

function formatPeriod(ms: number, unit: Timeline["unit"]) {
  const date = new Date(ms);
  if (unit === "quarter") {
    return `Q${Math.floor(date.getUTCMonth() / 3) + 1} ${date.getUTCFullYear()}`;
  }
  if (unit === "semester") {
    return `S${date.getUTCMonth() < 6 ? 1 : 2} ${date.getUTCFullYear()}`;
  }
  if (unit === "year") {
    return String(date.getUTCFullYear());
  }
  return new Intl.DateTimeFormat(getLang(), {
    ...(unit === "day" || unit === "custom"
      ? { day: "2-digit", month: "short" }
      : unit === "week"
        ? { weekday: "short", day: "2-digit", month: "short" }
        : { month: "long", year: "numeric" }),
  }).format(date);
}

function ScheduleBar({
  label,
  start,
  end,
  timeline,
  kind,
  onMove,
  onResize,
  busy,
}: {
  label: string;
  start: string | null;
  end: string | null;
  timeline: Timeline;
  kind: "sprint" | "task";
  onMove: (deltaPeriods: number) => void | Promise<void>;
  onResize: (
    edge: "start" | "end",
    deltaPeriods: number,
  ) => void | Promise<void>;
  busy: boolean;
}) {
  const pointerStart = useRef<number | null>(null);
  const resizeEdge = useRef<"start" | "end" | null>(null);
  const [previewOffset, setPreviewOffset] = useState(0);
  const [previewWidth, setPreviewWidth] = useState(0);
  const style = barStyle(start, end, timeline);
  if (!style) return null;
  const scheduleLabel =
    kind === "sprint"
      ? t("plan.sprint_bar", {
          name: label,
          start: formatDate(start),
          end: formatDate(end),
        })
      : t("plan.task_bar", {
          title: label,
          start: formatDate(start),
          end: formatDate(end),
        });
  const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
    if (busy || event.button !== 0) return;
    pointerStart.current = event.clientX;
    event.currentTarget.setPointerCapture(event.pointerId);
  };

  const onResizePointerDown = (
    event: PointerEvent<HTMLDivElement>,
    edge: "start" | "end",
  ) => {
    if (busy || event.button !== 0) return;
    event.stopPropagation();
    pointerStart.current = event.clientX;
    resizeEdge.current = edge;
    event.currentTarget.setPointerCapture(event.pointerId);
  };

  const onPointerMove = (event: PointerEvent<HTMLDivElement>) => {
    if (pointerStart.current === null) return;
    const delta = event.clientX - pointerStart.current;
    if (resizeEdge.current === "start") {
      setPreviewOffset(delta);
      setPreviewWidth(-delta);
    } else if (resizeEdge.current === "end") {
      setPreviewWidth(delta);
    } else {
      setPreviewOffset(delta);
    }
  };

  const finishPointer = (event: PointerEvent<HTMLDivElement>) => {
    if (pointerStart.current === null) return;
    const deltaPeriods = Math.round(
      (event.clientX - pointerStart.current) / timeline.periodWidth,
    );
    const edge = resizeEdge.current;
    pointerStart.current = null;
    resizeEdge.current = null;
    setPreviewOffset(0);
    setPreviewWidth(0);
    if (event.currentTarget.hasPointerCapture(event.pointerId)) {
      event.currentTarget.releasePointerCapture(event.pointerId);
    }
    if (edge && deltaPeriods !== 0) {
      void onResize(edge, deltaPeriods);
    } else if (deltaPeriods !== 0) {
      void onMove(deltaPeriods);
    }
  };

  const onResizeKeyDown = (
    event: KeyboardEvent<HTMLDivElement>,
    edge: "start" | "end",
  ) => {
    if (
      busy ||
      (event.key !== "ArrowLeft" && event.key !== "ArrowRight")
    ) {
      return;
    }
    event.stopPropagation();
    event.preventDefault();
    void onResize(
      edge,
      event.key === "ArrowLeft" ? -1 : 1,
    );
  };

  const onKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (busy || (event.key !== "ArrowLeft" && event.key !== "ArrowRight")) {
      return;
    }
    event.preventDefault();
    void onMove(event.key === "ArrowLeft" ? -1 : 1);
  };

  return (
    <div
      role="button"
      tabIndex={busy ? -1 : 0}
      aria-disabled={busy}
      aria-label={scheduleLabel}
      title={scheduleLabel}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={finishPointer}
      onPointerCancel={() => {
        pointerStart.current = null;
        resizeEdge.current = null;
        setPreviewOffset(0);
        setPreviewWidth(0);
      }}
      onKeyDown={onKeyDown}
      className={`absolute top-1/2 z-10 h-7 -translate-y-1/2 cursor-grab rounded-sm shadow-sm outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
        kind === "sprint"
          ? "bg-indigo-500"
          : "bg-teal-500"
      }`}
      style={{
        left: style.left + previewOffset,
        width: style.width + previewWidth,
      }}
    >
      <div
        role="button"
        tabIndex={busy ? -1 : 0}
        aria-label={t("plan.resize_start", { label })}
        onPointerDown={(event) => onResizePointerDown(event, "start")}
        onKeyDown={(event) => onResizeKeyDown(event, "start")}
        className={`absolute inset-y-0 left-0 w-2 cursor-ew-resize ${
          kind === "sprint" ? "bg-indigo-700/70" : "bg-teal-700/70"
        }`}
      />
      <div
        role="button"
        tabIndex={busy ? -1 : 0}
        aria-label={t("plan.resize_end", { label })}
        onPointerDown={(event) => onResizePointerDown(event, "end")}
        onKeyDown={(event) => onResizeKeyDown(event, "end")}
        className={`absolute inset-y-0 right-0 w-2 cursor-ew-resize ${
          kind === "sprint" ? "bg-indigo-700/70" : "bg-teal-700/70"
        }`}
      />
    </div>
  );
}

function TimelineCell({
  timeline,
  children,
  selectable = false,
  busy = false,
  ariaLabel,
  onSelectRange,
}: {
  timeline: Timeline;
  children?: ReactNode;
  selectable?: boolean;
  busy?: boolean;
  ariaLabel?: string;
  onSelectRange?: (startMs: number, endMs: number) => void;
}) {
  const periodWidth = timeline.periodWidth;
  const selectionStart = useRef<number | null>(null);
  const [selection, setSelection] = useState<{
    startMs: number;
    endMs: number;
  } | null>(null);

  const dateAtClientX = (
    event: PointerEvent<HTMLDivElement>,
  ) => {
    const rect = event.currentTarget.getBoundingClientRect();
    const offset = Math.max(0, event.clientX - rect.left);
    const periodIndex = Math.floor(offset / periodWidth);
    const boundedIndex = Math.min(
      Math.max(periodIndex, 0),
      timeline.periodCount - 1,
    );
    return timeline.periodStarts[boundedIndex] ?? timeline.startMs;
  };

  const onPointerDown = (event: PointerEvent<HTMLDivElement>) => {
    if (!selectable || busy || event.button !== 0) return;
    const startMs = dateAtClientX(event);
    selectionStart.current = startMs;
    setSelection({ startMs, endMs: startMs });
    event.currentTarget.setPointerCapture?.(event.pointerId);
  };

  const onPointerMove = (event: PointerEvent<HTMLDivElement>) => {
    if (selectionStart.current === null) return;
    const currentMs = dateAtClientX(event);
    setSelection({
      startMs: Math.min(selectionStart.current, currentMs),
      endMs: Math.max(selectionStart.current, currentMs),
    });
  };

  const finishPointer = (event: PointerEvent<HTMLDivElement>) => {
    if (selectionStart.current === null) return;
    const currentMs = dateAtClientX(event);
    const startMs = Math.min(selectionStart.current, currentMs);
    const endMs = Math.max(selectionStart.current, currentMs);
    selectionStart.current = null;
    setSelection(null);
    if (event.currentTarget.hasPointerCapture?.(event.pointerId)) {
      event.currentTarget.releasePointerCapture?.(event.pointerId);
    }
    onSelectRange?.(startMs, endMs);
  };

  const selectionStyle = selection
    ? {
        left: timelinePosition(selection.startMs, timeline),
        width:
          timelinePosition(selection.endMs + DAY_MS, timeline) -
          timelinePosition(selection.startMs, timeline),
      }
    : null;

  return (
    <div
      aria-label={selectable ? ariaLabel : undefined}
      data-plan-selectable={selectable ? ariaLabel : undefined}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={finishPointer}
      onPointerCancel={() => {
        selectionStart.current = null;
        setSelection(null);
      }}
      className={`relative border-b border-slate-200 dark:border-slate-800 ${
        selectable ? "cursor-crosshair" : ""
      }`}
      style={{
        height: ROW_HEIGHT,
        backgroundImage: `repeating-linear-gradient(to right, transparent 0, transparent ${periodWidth - 1}px, rgba(148,163,184,.28) ${periodWidth - 1}px, rgba(148,163,184,.28) ${periodWidth}px)`,
      }}
    >
      {children}
      {selectionStyle && (
        <div
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 h-7 -translate-y-1/2 rounded-sm bg-teal-500/60"
          style={selectionStyle}
        />
      )}
    </div>
  );
}

export function GanttChart({
  sprints,
  tasks,
  username,
  workspaceID,
  busy,
  onMoveTask,
  onMoveSprint,
  onResizeTask,
  onResizeSprint,
  onSetTaskSchedule,
  onSetSprintSchedule,
  onCreateTask,
  onMoveTaskToSprint,
}: Props) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  const [scale, setScale] = useState<TimelineScale>("auto");
  const [customDays, setCustomDays] = useState(7);
  const scrollRef = useRef<HTMLDivElement>(null);
  const [chartWidth, setChartWidth] = useState(0);
  const [isMobile, setIsMobile] = useState(false);
  const [draggedTaskID, setDraggedTaskID] = useState<string | null>(null);
  const [dropSprintID, setDropSprintID] = useState<string | null>(null);
  const labelWidth = isMobile ? 168 : LABEL_WIDTH;

  useEffect(() => {
    if (typeof window.matchMedia !== "function") return;
    const media = window.matchMedia("(max-width: 639px)");
    const update = () => setIsMobile(media.matches);
    update();
    media.addEventListener("change", update);
    return () => media.removeEventListener("change", update);
  }, []);

  useEffect(() => {
    const element = scrollRef.current;
    if (!element) return;
    const updateWidth = () => setChartWidth(element.clientWidth);
    updateWidth();
    if (!window.ResizeObserver) return;
    const observer = new ResizeObserver(updateWidth);
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  const visibleTasks = useMemo(
    () =>
      tasks.filter(
        (task) =>
          !task.archived_at &&
          task.sprint_id &&
          expanded.has(task.sprint_id),
      ),
    [tasks, expanded],
  );
  const timeline = useMemo(
    () => calculateTimeline(sprints, visibleTasks, scale, customDays),
    [sprints, visibleTasks, scale, customDays],
  );
  const timelineWidth = Math.max(
    timeline.periodCount * timeline.periodWidth,
    chartWidth - labelWidth,
  );
  const displayTimeline = useMemo(
    () => ({
      ...timeline,
      periodWidth: timelineWidth / timeline.periodCount,
    }),
    [timeline, timelineWidth],
  );
  const edges = useMemo(
    () => dependencyEdges(visibleTasks, workspaceID),
    [visibleTasks, workspaceID],
  );
  const rowLayout = useMemo(() => {
    const taskRows = new Map<string, number>();
    let rowIndex = 0;
    for (const sprint of sprints) {
      rowIndex += 1;
      if (!expanded.has(sprint.id)) continue;
      const sprintTasks = tasks.filter(
        (task) =>
          !task.archived_at && task.sprint_id === sprint.id,
      );
      if (sprintTasks.length === 0) {
        rowIndex += 1;
        continue;
      }
      for (const task of sprintTasks) {
        taskRows.set(task.id, rowIndex);
        rowIndex += 1;
      }
    }
    return { taskRows, rowCount: rowIndex };
  }, [sprints, tasks, expanded]);

  const toggleSprint = (sprintID: string) => {
    setExpanded((current) => {
      const next = new Set(current);
      if (next.has(sprintID)) next.delete(sprintID);
      else next.add(sprintID);
      return next;
    });
  };

  const onGridKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (
      event.defaultPrevented ||
      event.target !== event.currentTarget ||
      !scrollRef.current
    ) {
      return;
    }
    if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
      event.preventDefault();
      scrollRef.current.scrollBy({
        left:
          event.key === "ArrowLeft"
            ? -displayTimeline.periodWidth
            : displayTimeline.periodWidth,
        behavior: "smooth",
      });
    } else if (event.key === "ArrowUp" || event.key === "ArrowDown") {
      event.preventDefault();
      scrollRef.current.scrollBy({
        top: event.key === "ArrowUp" ? -ROW_HEIGHT : ROW_HEIGHT,
        behavior: "smooth",
      });
    }
  };

  const dependencyDescriptions = edges
    .map((edge) => {
      const predecessor = visibleTasks.find(
        (task) => task.id === edge.predecessorID,
      );
      const successor = visibleTasks.find(
        (task) => task.id === edge.successorID,
      );
      if (!predecessor || !successor) return null;
      return t("plan.dependency_text", {
        predecessor: predecessor.title,
        successor: successor.title,
      });
    })
    .filter((description): description is string => Boolean(description));

  const dateOnly = (ms: number) =>
    new Date(ms).toISOString().slice(0, 10);
  const taskDateTime = (ms: number) =>
    new Date(ms).toISOString();

  return (
    <div className="mx-auto flex h-full w-full max-w-5xl flex-col gap-2">
      <div className="flex flex-wrap items-center gap-1.5 sm:gap-2">
        <label
          htmlFor="plan-timeline-scale"
          className="text-xs text-slate-600 sm:text-sm dark:text-slate-300"
        >
          {t("plan.scale_label")}
        </label>
        <Dropdown<TimelineScale>
          id="plan-timeline-scale"
          ariaLabel={t("plan.scale_label")}
          value={scale}
          options={[
            { value: "auto", label: t("plan.scale_auto") },
            { value: "day", label: t("plan.scale_day") },
            { value: "week", label: t("plan.scale_week") },
            { value: "month", label: t("plan.scale_month") },
            { value: "quarter", label: t("plan.scale_quarter") },
            { value: "semester", label: t("plan.scale_semester") },
            { value: "year", label: t("plan.scale_year") },
            { value: "custom", label: t("plan.scale_custom") },
          ]}
          onChange={setScale}
          customValue="custom"
          customInput={
            <label className="flex items-center gap-2 text-xs text-slate-600 dark:text-slate-300">
              {t("plan.custom_days")}
              <input
                type="number"
                min={1}
                max={365}
                value={customDays}
                onChange={(event) =>
                  setCustomDays(
                    Math.min(
                      365,
                      Math.max(1, Number(event.target.value) || 1),
                    ),
                  )
                }
                className="h-8 w-20 rounded border border-slate-300 bg-white px-2 text-sm dark:border-slate-700 dark:bg-slate-950"
                style={{ borderRadius: "4px" }}
              />
            </label>
          }
          triggerClassName="h-8 !px-2 text-xs sm:h-9 sm:px-3 sm:text-sm"
          menuClassName="min-w-40 !z-50"
        />
      </div>
      {!timeline.hasSchedule && (
        <p role="status" className="text-sm text-slate-500 dark:text-slate-400">
          {t("plan.no_schedule")} {t("plan.select_schedule_hint")}
        </p>
      )}
      <div
        ref={scrollRef}
        role="grid"
        aria-label={t("plan.chart_label")}
        aria-busy={busy}
        aria-describedby="plan-dependency-descriptions"
        tabIndex={0}
        onKeyDown={onGridKeyDown}
        className="min-h-0 max-h-[calc(100dvh-12rem)] flex-1 overflow-auto rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
        style={{ borderRadius: "4px" }}
      >
        <div id="plan-dependency-descriptions" className="sr-only">
          {dependencyDescriptions.map((description, index) => (
            <p key={index}>{description}</p>
          ))}
        </div>
        <div
          className="grid"
          style={{
            position: "relative",
            gridTemplateColumns: `${labelWidth}px ${timelineWidth}px`,
            minWidth: labelWidth + timelineWidth,
          }}
        >
          <svg
            aria-hidden="true"
            className="pointer-events-none absolute z-20"
            style={{
              left: labelWidth,
              top: HEADER_HEIGHT,
              width: timelineWidth,
              height: rowLayout.rowCount * ROW_HEIGHT,
            }}
          >
            <defs>
              <marker
                id="plan-dependency-arrow"
                markerWidth="8"
                markerHeight="8"
                refX="7"
                refY="4"
                orient="auto"
              >
                <path d="M0,0 L8,4 L0,8 Z" fill="#ec4899" />
              </marker>
            </defs>
            {edges.map((edge) => {
              const predecessor = visibleTasks.find(
                (task) => task.id === edge.predecessorID,
              );
              const successor = visibleTasks.find(
                (task) => task.id === edge.successorID,
              );
              const predecessorStyle = predecessor
                ? barStyle(
                    predecessor.started_at,
                    predecessor.due_date,
                    timeline,
                  )
                : null;
              const successorStyle = successor
                ? barStyle(
                    successor.started_at,
                    successor.due_date,
                    timeline,
                  )
                : null;
              const predecessorRow = rowLayout.taskRows.get(edge.predecessorID);
              const successorRow = rowLayout.taskRows.get(edge.successorID);
              if (
                !predecessorStyle ||
                !successorStyle ||
                predecessorRow === undefined ||
                successorRow === undefined
              ) {
                return null;
              }
              const x1 =
                predecessorStyle.left + predecessorStyle.width;
              const x2 = successorStyle.left;
              const y1 = predecessorRow * ROW_HEIGHT + ROW_HEIGHT / 2;
              const y2 = successorRow * ROW_HEIGHT + ROW_HEIGHT / 2;
              const control = Math.max(24, Math.abs(x2 - x1) / 2);
              return (
                <path
                  key={`${edge.predecessorID}-${edge.successorID}`}
                  d={`M ${x1} ${y1} C ${x1 + control} ${y1}, ${x2 - control} ${y2}, ${x2} ${y2}`}
                  fill="none"
                  stroke="#ec4899"
                  strokeWidth="2"
                  markerEnd="url(#plan-dependency-arrow)"
                />
              );
            })}
          </svg>
          <div
            className="sticky left-0 top-0 z-30 flex items-center border-b border-r border-slate-200 bg-slate-50 px-2 text-xs sm:px-4 sm:text-sm dark:border-slate-800 dark:bg-slate-900"
            style={{ height: HEADER_HEIGHT }}
          >
            {t("plan.timeline_label")}
          </div>
          <div
            className="sticky top-0 z-20 grid border-b border-slate-200 bg-slate-50 dark:border-slate-800 dark:bg-slate-900"
            style={{
              gridTemplateColumns: `repeat(${timeline.periodCount}, ${displayTimeline.periodWidth}px)`,
              height: HEADER_HEIGHT,
            }}
          >
            {Array.from({ length: timeline.periodCount }, (_, index) => (
              <div
                key={index}
                className="flex items-center justify-center border-r border-slate-200 px-2 text-center text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400"
              >
                {formatPeriod(
                  timeline.periodStarts[index] ?? timeline.startMs,
                  timeline.unit,
                )}
              </div>
            ))}
          </div>

          {sprints.map((sprint) => {
            const isExpanded = expanded.has(sprint.id);
            const sprintTasks = tasks.filter(
              (task) =>
                !task.archived_at && task.sprint_id === sprint.id,
            );
            const sprintInterval = validInterval(
              sprint.start_date,
              sprint.end_date,
            );
            return (
              <div
                key={sprint.id}
                id={`plan-sprint-${sprint.id}`}
                className="contents"
              >
                <div
                  role="row"
                  onDragOver={(event) => {
                    if (!draggedTaskID) return;
                    event.preventDefault();
                    event.dataTransfer.dropEffect = "move";
                    setDropSprintID(sprint.id);
                  }}
                  onDragLeave={(event) => {
                    const nextTarget = event.relatedTarget;
                    if (
                      !(nextTarget instanceof Node) ||
                      !event.currentTarget.contains(nextTarget)
                    ) {
                      setDropSprintID(null);
                    }
                  }}
                  onDrop={(event) => {
                    event.preventDefault();
                    const taskID =
                      event.dataTransfer.getData("text/plain") || draggedTaskID;
                    const task = tasks.find((item) => item.id === taskID);
                    setDraggedTaskID(null);
                    setDropSprintID(null);
                    if (task && task.sprint_id !== sprint.id) {
                      void onMoveTaskToSprint?.(task, sprint.id);
                    }
                  }}
                  className={`sticky left-0 z-20 flex items-center justify-between gap-1.5 border-b border-r border-slate-200 bg-white px-2 transition sm:gap-2 sm:px-3 dark:border-slate-800 dark:bg-slate-950${
                    dropSprintID === sprint.id ? " ring-2 ring-inset ring-indigo-500" : ""
                  }`}
                  style={{ height: ROW_HEIGHT }}
                >
                  <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-semibold text-slate-900 sm:text-base dark:text-slate-100">
                      {sprint.name}
                    </span>
                  </span>
                  <div className="flex shrink-0 items-center gap-1">
                    <button
                      type="button"
                      aria-label={t("plan.create_task", { name: sprint.name })}
                      title={t("plan.create_task", { name: sprint.name })}
                      onClick={() => onCreateTask?.(sprint)}
                      disabled={busy}
                      className="inline-flex h-7 w-7 items-center justify-center rounded border border-slate-200 text-slate-600 transition hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-700 disabled:cursor-not-allowed disabled:opacity-50 sm:h-8 sm:w-8 dark:border-slate-700 dark:text-slate-300 dark:hover:border-indigo-700 dark:hover:bg-indigo-950 dark:hover:text-indigo-300"
                      style={{ borderRadius: "4px" }}
                    >
                      <IconPlus aria-hidden="true" className="h-4 w-4" />
                    </button>
                    <button
                      type="button"
                      aria-expanded={isExpanded}
                      aria-controls={`plan-sprint-${sprint.id}`}
                      aria-label={t("plan.sprint_toggle", {
                        name: sprint.name,
                      })}
                      onClick={() => toggleSprint(sprint.id)}
                      className="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded border border-slate-200 text-sm text-slate-600 transition hover:text-slate-900 sm:h-8 sm:w-8 dark:border-slate-700 dark:text-slate-300 dark:hover:text-white"
                      style={{ borderRadius: "4px" }}
                    >
                      {isExpanded ? (
                        <IconChevronUp
                          aria-hidden="true"
                          focusable="false"
                          className="h-4 w-4"
                        />
                      ) : (
                        <IconChevronDown
                          aria-hidden="true"
                          focusable="false"
                          className="h-4 w-4"
                        />
                      )}
                    </button>
                  </div>
                </div>
                <TimelineCell
                  timeline={displayTimeline}
                  selectable={!sprintInterval}
                  busy={busy}
                  ariaLabel={t("plan.select_sprint_schedule", {
                    name: sprint.name,
                  })}
                  onSelectRange={(startMs, endMs) =>
                    onSetSprintSchedule(
                      sprint,
                      dateOnly(startMs),
                      dateOnly(endMs),
                    )
                  }
                >
                  <ScheduleBar
                    kind="sprint"
                    label={sprint.name}
                    start={sprint.start_date}
                    end={sprint.end_date}
                    timeline={displayTimeline}
                    busy={busy}
                    onMove={(deltaPeriods) =>
                      onMoveSprint(
                        sprint,
                        deltaPeriods,
                        displayTimeline.unit,
                        displayTimeline.customDays,
                      )
                    }
                    onResize={(edge, deltaPeriods) =>
                      onResizeSprint(
                        sprint,
                        edge,
                        deltaPeriods,
                        displayTimeline.unit,
                        displayTimeline.customDays,
                      )
                    }
                  />
                </TimelineCell>

                {isExpanded && sprintTasks.length === 0 && (
                  <div
                    className="sticky left-0 z-20 flex items-center border-b border-r border-slate-200 bg-slate-50 px-2 text-sm text-slate-500 sm:px-3 dark:border-slate-800 dark:bg-slate-900 dark:text-slate-400"
                    style={{ height: ROW_HEIGHT }}
                  >
                    {t("plan.no_tasks")}
                  </div>
                )}
                {isExpanded &&
                  sprintTasks.map((task) => {
                    const taskInterval = validInterval(
                      task.started_at,
                      task.due_date,
                    );
                    return (
                      <div key={task.id} className="contents">
                        <div
                          role="row"
                          className="sticky left-0 z-20 flex items-center border-b border-r border-slate-200 bg-slate-50 px-2 sm:px-3 dark:border-slate-800 dark:bg-slate-900"
                          style={{ height: ROW_HEIGHT }}
                        >
                          <span className="relative flex min-w-0 items-start gap-1.5 sm:gap-2">
                            <span
                              aria-label={t(`tasks.status.${task.status}`)}
                              title={t(`tasks.status.${task.status}`)}
                              className={`absolute left-0 mt-[0.35rem] h-2 w-2 shrink-0 rounded-full sm:relative sm:left-auto ${
                                TASK_STATUS_DOT[task.status] ?? "bg-slate-400"
                              }`}
                            />
                            <a
                              href={`/${username}/tasks?workspace=${encodeURIComponent(workspaceID)}&view=list#detail`}
                              aria-label={t("plan.task_link", {
                                title: task.title,
                              })}
                              draggable={!busy}
                              onDragStart={(event) => {
                                event.dataTransfer.effectAllowed = "move";
                                event.dataTransfer.setData("text/plain", task.id);
                                setDraggedTaskID(task.id);
                              }}
                              onDragEnd={() => {
                                setDraggedTaskID(null);
                                setDropSprintID(null);
                              }}
                              className="truncate pl-3.5 text-xs font-normal text-slate-700 underline-offset-2 hover:underline sm:pl-0 sm:text-sm dark:text-slate-300"
                            >
                              {task.title}
                            </a>
                          </span>
                        </div>
                        <TimelineCell
                          timeline={displayTimeline}
                          selectable={!taskInterval}
                          busy={busy}
                          ariaLabel={t("plan.select_task_schedule", {
                            title: task.title,
                          })}
                          onSelectRange={(startMs, endMs) =>
                            onSetTaskSchedule(
                              task,
                              taskDateTime(startMs),
                              taskDateTime(endMs),
                            )
                          }
                        >
                          <ScheduleBar
                            kind="task"
                            label={task.title}
                            start={task.started_at}
                            end={task.due_date}
                            timeline={displayTimeline}
                            busy={busy}
                            onMove={(deltaPeriods) =>
                              onMoveTask(
                                task,
                                deltaPeriods,
                                displayTimeline.unit,
                                displayTimeline.customDays,
                              )
                            }
                            onResize={(edge, deltaPeriods) =>
                              onResizeTask(
                                task,
                                edge,
                                deltaPeriods,
                                displayTimeline.unit,
                                displayTimeline.customDays,
                              )
                            }
                          />
                        </TimelineCell>
                      </div>
                    );
                  })}
                {isExpanded && sprintTasks.length === 0 && (
                  <TimelineCell timeline={displayTimeline} />
                )}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
