import type { PrivatePageProps } from "../../../../components/private-app/contract";

function Block({ className }: { className: string }) {
  return <div aria-hidden="true" className={`animate-pulse bg-slate-200 dark:bg-slate-800 ${className}`} />;
}

export function WorkspaceListSkeleton() {
  return (
    <ul aria-hidden="true" className="divide-y divide-slate-200 dark:divide-slate-800">
      {[0, 1].map((item) => (
        <li key={item} className="flex items-center justify-between gap-4 px-5 py-4">
          <div className="min-w-0 flex-1 space-y-2.5">
            <Block className="h-5 w-36" />
            <Block className="h-4 w-64 max-w-full" />
          </div>
          <Block className="h-9 w-24 shrink-0" />
        </li>
      ))}
    </ul>
  );
}

function WorkspaceManageSkeleton() {
  return (
    <div aria-hidden="true" data-route-skeleton="workspaces" className="space-y-3">
      <Block className="h-5 w-48" />
      <div className="flex gap-2 border-b border-slate-200 pb-2 dark:border-slate-800">
        <Block className="h-8 w-24" />
        <Block className="h-8 w-24" />
        <Block className="h-8 w-24" />
      </div>
      <div className="flex gap-3">
        <Block className="h-10 flex-1" />
        <Block className="h-10 w-24" />
      </div>
      <div className="divide-y divide-slate-200 border border-slate-200 dark:divide-slate-800 dark:border-slate-800">
        {[0, 1, 2].map((item) => (
          <div key={item} className="flex items-center justify-between gap-3 px-4 py-3">
            <div className="space-y-2">
              <Block className="h-4 w-40" />
              <Block className="h-3 w-24" />
            </div>
            <Block className="h-8 w-20" />
          </div>
        ))}
      </div>
    </div>
  );
}

function InvitationSkeleton() {
  return (
    <div aria-hidden="true" data-route-skeleton="workspaces" className="card max-w-xl space-y-4 p-5">
      <Block className="h-5 w-2/3" />
      <Block className="h-4 w-full" />
      <Block className="h-4 w-4/5" />
      <Block className="h-9 w-28" />
    </div>
  );
}

export function WorkspacePageSkeleton({ search }: PrivatePageProps) {
  const params = new URLSearchParams(search);
  if (params.has("invitation")) return <InvitationSkeleton />;
  if (params.get("view") === "manage") return <WorkspaceManageSkeleton />;

  return (
    <div aria-hidden="true" data-route-skeleton="workspaces" className="w-full">
      <div className="mb-3 space-y-2">
        <Block className="h-5 w-40" />
        <Block className="h-3 w-64 max-w-full" />
      </div>
      <div className="mb-4 flex gap-3">
        <Block className="h-11 flex-1" />
        <Block className="h-11 w-24" />
      </div>
      <div className="overflow-hidden rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950">
        <div className="border-b border-slate-200 px-5 py-3 dark:border-slate-800">
          <Block className="h-3 w-28" />
        </div>
        <WorkspaceListSkeleton />
      </div>
    </div>
  );
}
