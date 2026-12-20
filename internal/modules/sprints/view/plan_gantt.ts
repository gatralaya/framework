import type { Sprint, SprintTask } from "./plan_types";

export type TimelineUnit =
  | "day"
  | "week"
  | "month"
  | "quarter"
  | "semester"
  | "year"
  | "custom";

export type TimelineScale = TimelineUnit | "auto";

export type Timeline = {
  unit: TimelineUnit;
  periodMs: number;
  periodWidth: number;
  startMs: number;
  endMs: number;
  periodCount: number;
  periodStarts: number[];
  customDays: number;
  hasSchedule: boolean;
};

export type DependencyEdge = {
  predecessorID: string;
  successorID: string;
};

export const DAY_MS = 24 * 60 * 60 * 1000;
const WEEK_MS = 7 * DAY_MS;
const DAY_PERIOD_WIDTH = 56;
const WEEK_PERIOD_WIDTH = 96;
const LARGE_PERIOD_WIDTH = 96;

export function parseDate(value: string | null | undefined) {
  if (!value) return null;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  return Date.UTC(date.getUTCFullYear(), date.getUTCMonth(), date.getUTCDate());
}

export function validInterval(
  startValue: string | null | undefined,
  endValue: string | null | undefined,
) {
  const start = parseDate(startValue);
  const end = parseDate(endValue);
  if (start === null || end === null || start > end) return null;
  return { start, end };
}

function startOfWeek(ms: number) {
  const date = new Date(ms);
  const day = date.getUTCDay();
  const offset = day === 0 ? 6 : day - 1;
  return ms - offset * DAY_MS;
}

function startOfMonth(ms: number) {
  const date = new Date(ms);
  return Date.UTC(date.getUTCFullYear(), date.getUTCMonth(), 1);
}

function startOfQuarter(ms: number) {
  const date = new Date(ms);
  const month = Math.floor(date.getUTCMonth() / 3) * 3;
  return Date.UTC(date.getUTCFullYear(), month, 1);
}

function startOfSemester(ms: number) {
  const date = new Date(ms);
  const month = date.getUTCMonth() < 6 ? 0 : 6;
  return Date.UTC(date.getUTCFullYear(), month, 1);
}

function startOfYear(ms: number) {
  const date = new Date(ms);
  return Date.UTC(date.getUTCFullYear(), 0, 1);
}

function addPeriod(ms: number, unit: TimelineUnit, amount: number, customDays: number) {
  const date = new Date(ms);
  switch (unit) {
    case "day":
      return ms + amount * DAY_MS;
    case "week":
      return ms + amount * WEEK_MS;
    case "custom":
      return ms + amount * customDays * DAY_MS;
    case "month":
      return Date.UTC(
        date.getUTCFullYear(),
        date.getUTCMonth() + amount,
        1,
      );
    case "quarter":
      return Date.UTC(
        date.getUTCFullYear(),
        date.getUTCMonth() + amount * 3,
        1,
      );
    case "semester":
      return Date.UTC(
        date.getUTCFullYear(),
        date.getUTCMonth() + amount * 6,
        1,
      );
    case "year":
      return Date.UTC(date.getUTCFullYear() + amount, 0, 1);
  }
}

function periodStart(ms: number, unit: TimelineUnit) {
  switch (unit) {
    case "day":
      return ms;
    case "week":
      return startOfWeek(ms);
    case "month":
      return startOfMonth(ms);
    case "quarter":
      return startOfQuarter(ms);
    case "semester":
      return startOfSemester(ms);
    case "year":
      return startOfYear(ms);
    case "custom":
      return ms;
  }
}

function fallbackTimeline(unit: TimelineUnit, customDays: number): Timeline {
  const today = Date.UTC(
    new Date().getUTCFullYear(),
    new Date().getUTCMonth(),
    new Date().getUTCDate(),
  );
  const count = unit === "day" ? 14 : unit === "week" ? 8 : 6;
  const start = periodStart(today, unit);
  const periodStarts = Array.from({ length: count + 1 }, (_, index) =>
    addPeriod(start, unit, index - Math.floor(count / 2), customDays),
  );
  return {
    unit,
    periodMs:
      unit === "day"
        ? DAY_MS
        : unit === "week"
          ? WEEK_MS
          : unit === "custom"
            ? customDays * DAY_MS
            : 0,
    periodWidth:
      unit === "day"
        ? DAY_PERIOD_WIDTH
        : unit === "week"
          ? WEEK_PERIOD_WIDTH
          : LARGE_PERIOD_WIDTH,
    startMs: periodStarts[0] ?? today,
    endMs: periodStarts[count] ?? today,
    periodCount: count,
    periodStarts,
    customDays,
    hasSchedule: false,
  };
}

export function calculateTimeline(
  sprints: Sprint[],
  tasks: SprintTask[],
  scale: TimelineScale = "auto",
  customDays = 7,
): Timeline {
  const intervals = [
    ...sprints.map((sprint) =>
      validInterval(sprint.start_date, sprint.end_date),
    ),
    ...tasks.map((task) => validInterval(task.started_at, task.due_date)),
  ].filter((interval): interval is { start: number; end: number } =>
    Boolean(interval),
  );

  if (intervals.length === 0) {
    const unit = scale === "auto" ? "day" : scale;
    return fallbackTimeline(unit, customDays);
  }

  const earliest = Math.min(...intervals.map((interval) => interval.start));
  const latest = Math.max(...intervals.map((interval) => interval.end));
  const spanDays = Math.ceil((latest - earliest) / DAY_MS);
  const unit: TimelineUnit =
    scale === "auto" ? (spanDays <= 42 ? "day" : "week") : scale;
  const periodMs =
    unit === "day"
      ? DAY_MS
      : unit === "week"
        ? WEEK_MS
        : unit === "custom"
          ? customDays * DAY_MS
          : 0;
  const periodWidth =
    unit === "day" ? DAY_PERIOD_WIDTH : WEEK_PERIOD_WIDTH;
  const alignedStart = addPeriod(
    periodStart(earliest, unit),
    unit,
    -1,
    customDays,
  );
  const alignedEnd = addPeriod(
    periodStart(latest, unit),
    unit,
    2,
    customDays,
  );
  const periodStarts: number[] = [];
  for (
    let current = alignedStart;
    current < alignedEnd;
    current = addPeriod(current, unit, 1, customDays)
  ) {
    periodStarts.push(current);
  }
  if (periodStarts[periodStarts.length - 1] !== alignedEnd) {
    periodStarts.push(alignedEnd);
  }
  const periodCount = periodStarts.length - 1;

  return {
    unit,
    periodMs,
    periodWidth,
    startMs: alignedStart,
    endMs: alignedEnd,
    periodCount,
    periodStarts,
    customDays,
    hasSchedule: true,
  };
}

export function timelinePosition(ms: number, timeline: Timeline) {
  const starts = timeline.periodStarts;
  if (starts.length < 2) return 0;
  const first = starts[0];
  const last = starts[starts.length - 1];
  if (first === undefined || last === undefined) return 0;
  if (ms <= first) return 0;
  if (ms >= last) {
    return timeline.periodCount * timeline.periodWidth;
  }
  let low = 0;
  let high = starts.length - 1;
  while (low + 1 < high) {
    const middle = Math.floor((low + high) / 2);
    const middleStart = starts[middle];
    if (middleStart !== undefined && middleStart <= ms) low = middle;
    else high = middle;
  }
  const lowStart = starts[low];
  const nextStart = starts[low + 1];
  if (lowStart === undefined || nextStart === undefined) return 0;
  const duration = nextStart - lowStart;
  const fraction = duration === 0 ? 0 : (ms - lowStart) / duration;
  return (low + fraction) * timeline.periodWidth;
}

export function barStyle(
  startValue: string | null | undefined,
  endValue: string | null | undefined,
  timeline: Timeline,
) {
  const interval = validInterval(startValue, endValue);
  if (!interval) return null;
  const left = timelinePosition(interval.start, timeline);
  const width =
    timelinePosition(interval.end + DAY_MS, timeline) - left;
  return { left, width: Math.max(width, timeline.periodWidth) };
}

function dependencyPathExists(
  taskID: string,
  targetID: string,
  tasksByID: Map<string, SprintTask>,
  visited: Set<string>,
  skipTaskID?: string,
  skipDependencyID?: string,
) {
  if (taskID === targetID) return true;
  if (visited.has(taskID)) return false;
  visited.add(taskID);
  const task = tasksByID.get(taskID);
  if (!task) return false;
  for (const dependencyID of task.dependency_task_ids ?? []) {
    if (
      taskID === skipTaskID &&
      dependencyID === skipDependencyID
    ) {
      continue;
    }
    if (
      dependencyPathExists(
        dependencyID,
        targetID,
        tasksByID,
        visited,
        skipTaskID,
        skipDependencyID,
      )
    ) {
      return true;
    }
  }
  return false;
}

export function dependencyEdges(
  tasks: SprintTask[],
  workspaceID: string,
) {
  const tasksByID = new Map(
    tasks
      .filter((task) => task.workspace_id === workspaceID)
      .map((task) => [task.id, task]),
  );
  const edges: DependencyEdge[] = [];
  for (const successor of tasksByID.values()) {
    for (const predecessorID of successor.dependency_task_ids ?? []) {
      const predecessor = tasksByID.get(predecessorID);
      if (!predecessor || predecessor.id === successor.id) continue;
      if (
        !validInterval(predecessor.started_at, predecessor.due_date) ||
        !validInterval(successor.started_at, successor.due_date)
      ) {
        continue;
      }
      if (
        dependencyPathExists(
          predecessor.id,
          successor.id,
          tasksByID,
          new Set(),
          successor.id,
          predecessor.id,
        )
      ) {
        continue;
      }
      edges.push({
        predecessorID: predecessor.id,
        successorID: successor.id,
      });
    }
  }
  return edges;
}
