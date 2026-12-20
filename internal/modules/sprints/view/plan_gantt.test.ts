import { describe, expect, it } from "vitest";
import { calculateTimeline } from "./plan_gantt";

describe("calculateTimeline", () => {
  it("uses a visible two-week fallback when no schedule exists", () => {
    const timeline = calculateTimeline([], []);
    expect(timeline.hasSchedule).toBe(false);
    expect(timeline.periodCount).toBe(14);
    expect(timeline.endMs - timeline.startMs).toBe(
      14 * 24 * 60 * 60 * 1000,
    );
  });

  it("creates calendar-aligned monthly periods", () => {
    const timeline = calculateTimeline(
      [{
        id: "sprint",
        workspace_id: "workspace",
        name: "Sprint",
        start_date: "2026-01-15",
        end_date: "2026-03-20",
      }],
      [],
      "month",
    );
    expect(timeline.unit).toBe("month");
    expect(timeline.periodCount).toBeGreaterThanOrEqual(5);
    expect(new Date(timeline.periodStarts[0] ?? 0).getUTCDate()).toBe(1);
  });
});
