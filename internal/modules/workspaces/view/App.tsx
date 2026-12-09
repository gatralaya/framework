import { useEffect, useMemo, useState, type FormEvent } from "react";
import { t } from "../../index/view/i18n";
import { PageTitle, SiteShell } from "../../index/view/shell";
import { Button } from "../../../components/button";
import { UserMenu, useCurrentUser } from "../../../components/user-menu";
import { InvitationAcceptance } from "./components/InvitationAcceptance";
import { WorkspaceManagementPage } from "./components/WorkspaceManagementPage";
import { WorkspaceManual } from "./components/WorkspaceManual";
import { createWorkspace, listWorkspaces } from "./api";
import type { Workspace } from "./types";

const WORKSPACE_PARAM = "workspace";
const VIEW_PARAM = "view";
const INVITATION_PARAM = "invitation";
const TOKEN_PARAM = "token";

// isUserNamespace mengenali path /{username}/...
function isUserNamespace(path: string): boolean {
  if (!path.startsWith("/")) return false;
  const first = path.split("/")[2] ?? "";
  return first.includes("@") || first.includes("%40");
}

type WorkspaceView = "list" | "manage";
type WorkspaceRoute = {
  workspace: string;
  view: WorkspaceView;
  invitation: string;
  token: string;
  path: string;
};

function routeFromParams(params: URLSearchParams): WorkspaceRoute {
  const workspace = params.get(WORKSPACE_PARAM) ?? "";
  const invitation = params.get(INVITATION_PARAM) ?? "";
  const token = params.get(TOKEN_PARAM) ?? "";
  const view =
    params.get(VIEW_PARAM) === "manage" && workspace ? "manage" : "list";
  const path =
    invitation && token
      ? invitationPath(invitation, token)
      : workspacePath(workspace, view);
  return { workspace, view, invitation, token, path };
}

function readWorkspaceRoute(): WorkspaceRoute {
  if (typeof window === "undefined") {
    return routeFromParams(new URLSearchParams());
  }
  const route = routeFromParams(new URLSearchParams(window.location.search));
  if (isUserNamespace(window.location.pathname)) {
    route.path = `${window.location.pathname}${window.location.search}`;
  }
  return route;
}

function workspacePath(workspaceID: string, view: WorkspaceView = "list") {
  const params = new URLSearchParams();
  if (workspaceID) params.set(WORKSPACE_PARAM, workspaceID);
  if (workspaceID && view === "manage") params.set(VIEW_PARAM, view);
  const query = params.toString();
  return query ? `/workspaces?${query}` : "/workspaces";
}

function invitationPath(invitationID: string, token: string) {
  const params = new URLSearchParams();
  params.set(INVITATION_PARAM, invitationID);
  params.set(TOKEN_PARAM, token);
  return `/workspaces?${params.toString()}`;
}

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function WorkspaceListSkeleton() {
  return (
    <div
      role="status"
      aria-label={t("workspaces.loading")}
      aria-busy="true"
    >
      <ul
        aria-hidden="true"
        className="divide-y divide-slate-200 dark:divide-slate-800"
      >
        {[0, 1].map((item) => (
          <li
            key={item}
            className="flex items-center justify-between gap-3 px-3 py-1.5"
          >
            <div className="min-w-0 flex-1 space-y-2">
              <div className="h-4 w-32 bg-slate-200 dark:bg-slate-800" />
              <div className="h-3 w-56 max-w-full bg-slate-200 dark:bg-slate-800" />
            </div>
            <div className="h-6 w-20 shrink-0 bg-slate-200 dark:bg-slate-800" />
          </li>
        ))}
      </ul>
    </div>
  );
}

type Props = {
  showHeader?: boolean;
  username?: string;
  userLoading?: boolean;
  workspaceID?: string;
  view?: WorkspaceView;
  onWorkspaceChange?: (workspaceID: string) => void;
  onManage?: (workspaceID: string) => void;
  onBackToList?: (workspaceID: string | null) => void;
};

export function WorkspacesPage({
  showHeader = true,
  username = "",
  userLoading = false,
  workspaceID = "",
  view = "list",
  onWorkspaceChange = () => {},
  onManage = () => {},
  onBackToList = () => {},
}: Props = {}) {
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [selectedID, setSelectedID] = useState(workspaceID);
  const [name, setName] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  const selected = useMemo(
    () => workspaces.find((workspace) => workspace.id === selectedID),
    [workspaces, selectedID],
  );

  useEffect(() => {
    setSelectedID(workspaceID);
  }, [workspaceID]);

  const load = async () => {
    if (!username) {
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    try {
      const data = await listWorkspaces(username);
      const list = data.workspaces ?? [];
      setWorkspaces(list);
      if (list.length > 0 && !list.some((item) => item.id === selectedID)) {
        const first = list[0];
        if (first) {
          onWorkspaceChange(first.id);
          setSelectedID(first.id);
        }
      }
    } catch (err: unknown) {
      setError(errorMessage(err, t("workspaces.error_load")));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (userLoading) {
      setLoading(true);
      return;
    }
    void load();
    // Daftar dimuat ulang saat halaman dibuka atau namespace pengguna berubah.
  }, [username, userLoading]);

  const create = async (event: FormEvent) => {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) return;
    setError("");
    setBusy(true);
    try {
      const data = await createWorkspace(username, trimmed);
      setWorkspaces((current) => [...current, data.workspace]);
      setName("");
      onWorkspaceChange(data.workspace.id);
      setSelectedID(data.workspace.id);
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.workspace.create_failed")));
    } finally {
      setBusy(false);
    }
  };

  if (view === "manage") {
    return (
      <div className="w-full" aria-busy={loading}>
        {selected?.type === "shared" ? (
          <WorkspaceManagementPage
            username={username}
            workspace={selected}
            onBack={(workspaceID) =>
              onBackToList(workspaceID === null ? null : workspaceID ?? selected.id)
            }
            onWorkspacesChanged={() => void load()}
          />
        ) : selected ? (
          <div className="space-y-3">
            <p className="text-sm text-slate-500 dark:text-slate-400">
              {t("workspaces.personal_locked")}
            </p>
            <Button
              variant="secondary"
              onClick={() => onBackToList(selected.id)}
              className="px-3 py-1 text-sm"
            >
              {t("workspaces.back")}
            </Button>
          </div>
        ) : loading ? (
          <p role="status" className="text-sm text-slate-500 dark:text-slate-400">
            {t("workspaces.loading")}
          </p>
        ) : (
          <p role="alert" className="text-sm text-red-600 dark:text-red-400">
            {error || t("workspaces.access_denied")}
          </p>
        )}
      </div>
    );
  }

  return (
    <div className="w-full" aria-busy={loading || busy}>
      {showHeader && (
        <div className="mb-3">
          <h1 className="text-base font-semibold tracking-tight">
            {t("workspaces.title")}
          </h1>
          <p className="text-xs text-slate-500 dark:text-slate-400">
            {t("workspaces.subtitle")}
          </p>
        </div>
      )}
      {error && (
        <p role="alert" className="mb-3 text-xs text-red-600 dark:text-red-400">
          {error}
        </p>
      )}
      <form className="mb-2 flex gap-1.5" onSubmit={create}>
        <input
          value={name}
          onChange={(event) => setName(event.target.value)}
          maxLength={80}
          placeholder={t("workspaces.name_placeholder")}
          aria-label={t("workspaces.name_placeholder")}
          className="h-8 min-w-0 flex-1 border border-slate-300 px-2 text-sm dark:border-slate-700 dark:bg-slate-950"
        />
        <Button
          type="submit"
          disabled={busy || !name.trim()}
          className="px-3 py-1 text-xs"
        >
          {t("workspaces.create")}
        </Button>
      </form>
      <div className="border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950">
        <div className="flex items-center justify-between gap-2 border-b border-slate-200 px-3 py-1.5 dark:border-slate-800">
          <h2 className="text-[11px] font-medium uppercase tracking-wide text-slate-500 dark:text-slate-400">
            {t("workspaces.list")}
          </h2>
          {loading && (
            <span aria-hidden="true" className="text-[11px] text-slate-500 dark:text-slate-400">
              {t("workspaces.loading")}
            </span>
          )}
        </div>
        {loading ? (
          <WorkspaceListSkeleton />
        ) : workspaces.length === 0 ? (
          <p className="px-3 py-4 text-xs text-slate-500 dark:text-slate-400">
            {t("workspaces.empty")}
          </p>
        ) : (
          <ul aria-label={t("workspaces.list")} className="divide-y divide-slate-200 dark:divide-slate-800">
            {workspaces.map((workspace) => {
              const active = workspace.id === selectedID;
              return (
                <li
                  key={workspace.id}
                  className={`flex items-center justify-between gap-3 px-3 py-1.5 ${
                    active ? "bg-indigo-50/60 dark:bg-indigo-950/20" : ""
                  }`}
                >
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium">{workspace.name}</p>
                    <p className="flex flex-wrap items-center gap-x-1 text-[11px] text-slate-500 dark:text-slate-400">
                      <span>
                        {workspace.type === "personal"
                          ? t("tasks.workspace.personal")
                          : t("tasks.workspace.shared")}
                        {" · "}
                        {t(`tasks.workspace.${workspace.role}`)}
                      </span>
                      {workspace.type === "personal" && (
                        <span>{t("workspaces.personal_locked")}</span>
                      )}
                    </p>
                  </div>
                  <div className="flex shrink-0 items-center gap-1.5">
                    {workspace.type === "shared" && (
                      <Button
                        variant="bare"
                        disabled={busy}
                        onClick={() => onManage(workspace.id)}
                        className="px-2 py-0.5 text-xs"
                      >
                        {t("workspaces.manage")}
                      </Button>
                    )}
                    <a
                      href={
                        username
                          ? `/${username}/tasks?${WORKSPACE_PARAM}=${encodeURIComponent(workspace.id)}&view=board`
                          : `/tasks?${WORKSPACE_PARAM}=${encodeURIComponent(workspace.id)}&view=board`
                      }
                      className="border border-slate-300 px-2 py-0.5 text-xs leading-5 text-slate-700 hover:bg-slate-50 dark:border-slate-700 dark:text-slate-200 dark:hover:bg-slate-900"
                    >
                      {t("workspaces.open_tasks")}
                    </a>
                  </div>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </div>
  );
}

export function WorkspacesApp() {
  const [route, setRoute] = useState<WorkspaceRoute>(readWorkspaceRoute);
  const [user, , userLoading] = useCurrentUser();

  useEffect(() => {
    if (user && window.location.pathname === "/workspaces") {
      window.history.replaceState(
        null,
        "",
        `/${user.email}${window.location.pathname}${window.location.search}${window.location.hash}`,
      );
    }
  }, [user]);

  useEffect(() => {
    const normalize = () => {
      const next = readWorkspaceRoute();
      setRoute(next);
      if (
        window.location.pathname === "/workspaces" &&
        `${window.location.pathname}${window.location.search}` !== next.path
      ) {
        window.history.replaceState(null, "", next.path);
      }
    };
    normalize();
    window.addEventListener("popstate", normalize);
    return () => window.removeEventListener("popstate", normalize);
  }, []);

  const navigate = (href: string) => {
    const target = new URL(href, window.location.href);
    const dynamicWorkspace = `/${user?.email ?? ""}/workspaces`;
    if (target.pathname !== "/workspaces" && target.pathname !== dynamicWorkspace) {
      window.location.assign(target.href);
      return;
    }
    const next = routeFromParams(target.searchParams);
    const base = isUserNamespace(target.pathname)
      ? target.pathname
      : dynamicWorkspace;
    const canonical = `${base}${target.search}`;
    if (`${window.location.pathname}${window.location.search}` !== canonical) {
      window.history.pushState(null, "", canonical);
    }
    next.path = canonical;
    setRoute(next);
  };

  const changeWorkspace = (workspaceID: string) => {
    navigate(workspacePath(workspaceID));
  };

  const manageWorkspace = (workspaceID: string) => {
    navigate(workspacePath(workspaceID, "manage"));
  };

  const backToList = (workspaceID: string | null) => {
    navigate(workspacePath(workspaceID ?? ""));
  };

  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.workspaces")}</PageTitle>}
      navPath={route.path}
      username={user?.email}
      onNavigate={navigate}
      contentClassName="max-w-3xl"
      mainClassName="px-4 py-4 sm:px-5 sm:py-5 lg:px-6"
      rightPanel={<WorkspaceManual />}
      headerTrailing={<UserMenu user={user} loading={userLoading} />}
    >
      {route.invitation && route.token ? (
        <InvitationAcceptance
          username={user?.email ?? ""}
          invitationID={route.invitation}
          token={route.token}
          onAccepted={(workspace) => changeWorkspace(workspace.id)}
          onBack={() => backToList(null)}
        />
      ) : (
        <WorkspacesPage
          showHeader={false}
          username={user?.email}
          userLoading={userLoading}
          workspaceID={route.workspace}
          view={route.view}
          onWorkspaceChange={changeWorkspace}
          onManage={manageWorkspace}
          onBackToList={backToList}
        />
      )}
    </SiteShell>
  );
}
