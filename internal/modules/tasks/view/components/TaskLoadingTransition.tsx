import {
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { TaskLoadingSkeleton, type TaskView } from "./TaskLoadingSkeleton";

type Phase = "loading" | "fading" | "loaded";

const FADE_DURATION_MS = 200;

type Props = {
  loading: boolean;
  view: TaskView;
  children: ReactNode;
};

export function TaskLoadingTransition({ loading, view, children }: Props) {
  const [phase, setPhase] = useState<Phase>(loading ? "loading" : "loaded");
  const previousView = useRef(view);

  useLayoutEffect(() => {
    if (previousView.current === view) return;
    previousView.current = view;
    setPhase("loading");
  }, [view]);

  useEffect(() => {
    if (loading) {
      if (phase !== "loading") setPhase("loading");
      return;
    }
    if (phase !== "loading") return;

    const frame = window.requestAnimationFrame(() => setPhase("fading"));
    return () => window.cancelAnimationFrame(frame);
  }, [loading, phase]);

  useEffect(() => {
    if (phase !== "fading") return;

    const duration = window.matchMedia?.(
      "(prefers-reduced-motion: reduce)",
    ).matches
      ? 0
      : FADE_DURATION_MS;
    const timeout = window.setTimeout(
      () => setPhase("loaded"),
      duration,
    );
    return () => window.clearTimeout(timeout);
  }, [phase]);

  const showSkeleton = loading || phase !== "loaded";
  const contentVisible = phase !== "loading";
  const fading = !loading && phase === "fading";

  return (
    <div className="grid">
      {showSkeleton && (
        <div
          data-task-transition-skeleton="true"
          className={`col-start-1 row-start-1 transition-opacity duration-200 ease-out motion-reduce:transition-none ${
            fading ? "opacity-0" : "opacity-100"
          }`}
        >
          <TaskLoadingSkeleton view={view} announce={loading} />
        </div>
      )}
      {!loading && (
        <div
          className={`col-start-1 row-start-1 transition-opacity duration-200 ease-out motion-reduce:transition-none ${
            contentVisible ? "opacity-100" : "opacity-0"
          }`}
        >
          {children}
        </div>
      )}
    </div>
  );
}
