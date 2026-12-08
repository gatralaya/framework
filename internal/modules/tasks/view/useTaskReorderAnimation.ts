import { useLayoutEffect, useRef } from "react";
import type { TaskGroup, TaskItem } from "./types";

export function useTaskReorderAnimation(
  items: TaskItem[],
  groups: TaskGroup[] = [],
) {
  const containerRef = useRef<HTMLDivElement>(null);
  const previousRects = useRef(new Map<string, DOMRect>());
  const safeItems = items ?? [];
  const safeGroups = groups ?? [];
  const orderKey = JSON.stringify({
    items: safeItems.map(({ id, status, position }) => [id, status, position]),
    groups: safeGroups.map(({ id, position }) => [id, position]),
  });

  useLayoutEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const nextRects = new Map<string, DOMRect>();
    const prefersReducedMotion =
      typeof window.matchMedia === "function" &&
      window.matchMedia("(prefers-reduced-motion: reduce)").matches;

    for (const element of container.querySelectorAll<HTMLElement>(
      "[data-task-id], [data-task-group-id]",
    )) {
      const key = element.dataset.taskId
        ? `task:${element.dataset.taskId}`
        : element.dataset.taskGroupId
          ? `group:${element.dataset.taskGroupId}`
          : null;
      if (!key) continue;

      const rect = element.getBoundingClientRect();
      nextRects.set(key, rect);
      const previous = previousRects.current.get(key);
      if (
        !previous ||
        prefersReducedMotion ||
        typeof element.animate !== "function"
      ) {
        continue;
      }

      const deltaX = previous.left - rect.left;
      const deltaY = previous.top - rect.top;
      if (deltaX === 0 && deltaY === 0) continue;

      element.animate(
        [
          { transform: `translate(${deltaX}px, ${deltaY}px)` },
          { transform: "translate(0, 0)" },
        ],
        { duration: 220, easing: "cubic-bezier(0.2, 0, 0, 1)" },
      );
    }

    previousRects.current = nextRects;
  }, [orderKey]);

  return containerRef;
}
