import {
  useEffect,
  useState,
  type FormEvent,
  type KeyboardEvent,
} from "react";
import { t } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";
import { CrudForm } from "../../../../components/private-app/crud";
import {
  deleteWorkspace,
  inviteWorkspaceMember,
  leaveWorkspace,
  listWorkspaceInvitations,
  listWorkspaceMembers,
  removeWorkspaceMember,
  resendWorkspaceInvitation,
  revokeWorkspaceInvitation,
  transferWorkspaceOwnership,
  updateWorkspace,
} from "../api";
import type {
  Workspace,
  WorkspaceInvitation,
  WorkspaceMember,
} from "../types";

type Props = {
  username: string;
  workspace: Workspace;
  onBack: (workspaceID: string | null) => void;
  onWorkspacesChanged?: () => void;
};

type WorkspaceTab = "members" | "invitations" | "settings";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

export function WorkspaceManagementPage({
  username,
  workspace,
  onBack,
  onWorkspacesChanged,
}: Props) {
  const [members, setMembers] = useState<WorkspaceMember[]>([]);
  const [invitations, setInvitations] = useState<WorkspaceInvitation[]>([]);
  const [email, setEmail] = useState("");
  const [nameDraft, setNameDraft] = useState(workspace.name);
  const [activeTab, setActiveTab] = useState<WorkspaceTab>("members");
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  const isOwner = workspace.role === "owner";
  const isShared = workspace.type === "shared";

  const load = async () => {
    setLoading(true);
    setError("");
    try {
      const memberData = await listWorkspaceMembers(username, workspace.id);
      setMembers(memberData.members);
      if (workspace.role === "owner") {
        const invitationData = await listWorkspaceInvitations(username, workspace.id);
        setInvitations(invitationData.invitations);
      } else {
        setInvitations([]);
      }
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.workspace.error_load")));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void load();
  }, [username, workspace.id]);

  useEffect(() => {
    setActiveTab("members");
  }, [workspace.id]);

  useEffect(() => {
    setNameDraft(workspace.name);
  }, [workspace.id, workspace.name]);

  const handleTabKeyDown = (
    event: KeyboardEvent<HTMLButtonElement>,
    current: WorkspaceTab,
  ) => {
    if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    const tabs: WorkspaceTab[] = ["members", "invitations", "settings"];
    const currentIndex = tabs.indexOf(current);
    const nextIndex =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? tabs.length - 1
          : (currentIndex +
              (event.key === "ArrowRight" ? 1 : -1) +
              tabs.length) %
            tabs.length;
    const next = tabs[nextIndex];
    if (!next) return;
    setActiveTab(next);
    document.getElementById(`workspace-tab-${next}`)?.focus();
  };

  const invite = async (event: FormEvent) => {
    event.preventDefault();
    const target = email.trim();
    if (!target) return;
    setBusy(true);
    setError("");
    setNotice("");
    try {
      await inviteWorkspaceMember(username, workspace.id, target);
      setEmail("");
      setNotice(t("tasks.workspace.invite_sent", { email: target }));
      await load();
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.workspace.invite_failed")));
    } finally {
      setBusy(false);
    }
  };

  const run = async (action: () => Promise<unknown>, reload = true) => {
    setBusy(true);
    setError("");
    try {
      await action();
      if (reload) await load();
      onWorkspacesChanged?.();
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.workspace.invite_failed")));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="space-y-3" aria-busy={loading || busy}>
      <header className="flex items-center gap-2">
        <h1 className="text-base font-semibold">
          {t("tasks.workspace.manage_title", { workspace: workspace.name })}
        </h1>
      </header>
        {error && activeTab !== "settings" && (
          <p role="alert" className="text-xs text-red-600 dark:text-red-400">
            {error}
          </p>
        )}
        {notice && (
          <p role="status" className="text-xs text-emerald-600 dark:text-emerald-400">
            {notice}
          </p>
        )}
        <div className="flex flex-col items-stretch gap-2 sm:flex-row sm:flex-wrap sm:items-center">
          <div
            role="tablist"
            aria-label={t("tasks.workspace.manage_title", { workspace: workspace.name })}
            className="grid w-full grid-cols-3 gap-1 rounded border border-slate-200 bg-slate-100 p-1 sm:inline-flex sm:w-auto sm:max-w-full sm:flex-wrap dark:border-slate-800 dark:bg-slate-900"
          >
            {(["members", "invitations", "settings"] as const).map((tab) => (
              <button
                key={tab}
                id={`workspace-tab-${tab}`}
                type="button"
                role="tab"
                aria-selected={activeTab === tab}
                aria-controls={`workspace-panel-${tab}`}
                tabIndex={activeTab === tab ? 0 : -1}
                onClick={() => setActiveTab(tab)}
                onKeyDown={(event) => handleTabKeyDown(event, tab)}
                className={`min-w-0 rounded px-1.5 py-2 text-[11px] font-medium sm:px-3 sm:py-1.5 sm:text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
                  activeTab === tab
                    ? "bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white"
                    : "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
                }`}
              >
                {t(`tasks.workspace.tab_${tab}`)}
              </button>
            ))}
          </div>
          <Button
            variant="bare"
            onClick={() => onBack(workspace.id)}
            className="border border-slate-300 px-2 py-1 text-xs sm:ml-auto dark:border-slate-700"
          >
            ← {t("workspaces.back")}
          </Button>
        </div>
        <div
          id="workspace-panel-members"
          role="tabpanel"
          aria-labelledby="workspace-tab-members"
          tabIndex={0}
          hidden={activeTab !== "members"}
          className="space-y-3"
        >
          {loading ? (
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {t("tasks.workspace.loading")}
            </p>
          ) : (
            <section aria-label={t("tasks.workspace.members")}>
              <h3 className="mb-1 text-xs font-semibold">{t("tasks.workspace.members")}</h3>
              <ul className="divide-y divide-slate-100 dark:divide-slate-800">
                {members.map((member) => (
                  <li key={member.id} className="flex items-center justify-between gap-2 py-1.5">
                    <span className="min-w-0 truncate text-sm">{member.email}</span>
                    <span className="flex shrink-0 items-center gap-2">
                      <span className="text-xs text-slate-500 dark:text-slate-400">
                        {t(`tasks.workspace.${member.role}`)}
                      </span>
                      {isOwner && member.role !== "owner" && (
                        <>
                          <Button
                            variant="bare"
                            disabled={busy}
                            aria-label={t("tasks.workspace.transfer")}
                            onClick={() =>
                              void run(() =>
                                transferWorkspaceOwnership(username, workspace.id, member.id),
                              )
                            }
                            className="px-1.5 py-0.5 text-xs"
                          >
                            {t("tasks.workspace.transfer")}
                          </Button>
                          <Button
                            variant="bare"
                            disabled={busy}
                            aria-label={t("tasks.workspace.remove", { email: member.email })}
                            onClick={() =>
                              void run(() => removeWorkspaceMember(username, workspace.id, member.id))
                            }
                            className="px-1.5 py-0.5 text-xs text-red-600"
                          >
                            {t("tasks.workspace.remove", { email: member.email })}
                          </Button>
                        </>
                      )}
                    </span>
                  </li>
                ))}
              </ul>
            </section>
          )}

        </div>
        <div
          id="workspace-panel-invitations"
          role="tabpanel"
          aria-labelledby="workspace-tab-invitations"
          tabIndex={0}
          hidden={activeTab !== "invitations"}
          className="space-y-3"
        >
          {isOwner && isShared ? (
            <>
              <section aria-label={t("tasks.workspace.invite")}>
                <h2 className="mb-1 text-xs font-semibold">{t("tasks.workspace.invite")}</h2>
                <form className="flex flex-wrap gap-2" onSubmit={invite}>
                  <input
                    type="email"
                    value={email}
                    onChange={(event) => setEmail(event.target.value)}
                    placeholder={t("tasks.workspace.invite_placeholder")}
                    aria-label={t("tasks.workspace.invite")}
                    className="min-w-0 flex-1 border border-slate-300 px-2 py-1 text-sm dark:border-slate-700 dark:bg-slate-950"
                  />
                  <Button type="submit" disabled={busy || !email.trim()} className="px-3 py-1 text-xs">
                    {t("tasks.workspace.invite")}
                  </Button>
                </form>
              </section>
              <section aria-label={t("tasks.workspace.pending_invitations")}>
                <h2 className="mb-1 text-xs font-semibold">
                  {t("tasks.workspace.pending_invitations")}
                </h2>
                {loading ? (
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    {t("tasks.workspace.loading")}
                  </p>
                ) : invitations.length === 0 ? (
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    {t("tasks.workspace.no_invitations")}
                  </p>
                ) : (
                  <ul className="divide-y divide-slate-100 dark:divide-slate-800">
                    {invitations.map((invitation) => (
                      <li
                        key={invitation.id}
                        className="flex items-center justify-between gap-2 py-1.5"
                      >
                        <span className="min-w-0 truncate text-sm">{invitation.email}</span>
                        <span className="flex shrink-0 gap-1">
                          <Button
                            variant="bare"
                            disabled={busy}
                            onClick={() =>
                              void run(() =>
                                resendWorkspaceInvitation(username, workspace.id, invitation.id),
                              )
                            }
                            className="px-1.5 py-0.5 text-xs"
                          >
                            {t("tasks.workspace.resend")}
                          </Button>
                          <Button
                            variant="bare"
                            disabled={busy}
                            onClick={() =>
                              void run(() =>
                                revokeWorkspaceInvitation(username, workspace.id, invitation.id),
                              )
                            }
                            className="px-1.5 py-0.5 text-xs text-red-600"
                          >
                            {t("tasks.workspace.revoke")}
                          </Button>
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            </>
          ) : (
            <p className="text-xs text-slate-500 dark:text-slate-400">
              {t("tasks.workspace.owner_invite_only")}
            </p>
          )}
        </div>
        <div
          id="workspace-panel-settings"
          role="tabpanel"
          aria-labelledby="workspace-tab-settings"
          tabIndex={0}
          hidden={activeTab !== "settings"}
          className="space-y-3"
        >
          {isOwner && isShared && (
            <section aria-label={t("tasks.workspace.rename")}>
              <h3 className="mb-1 text-xs font-semibold">
                {t("tasks.workspace.rename")}
              </h3>
              <CrudForm
                ariaLabel={t("tasks.workspace.rename")}
                busy={busy}
                error={error}
                submitLabel={t("tasks.workspace.rename")}
                submitDisabled={!nameDraft.trim() || nameDraft.trim() === workspace.name}
                className="flex flex-wrap gap-2"
                onSubmit={(event) => {
                  event.preventDefault();
                  const next = nameDraft.trim();
                  if (!next || next === workspace.name) return;
                  void run(async () => {
                    await updateWorkspace(username, workspace.id, next);
                    setNotice(next);
                  });
                }}
                actionsClassName="contents"
                submitClassName="px-3 py-1 text-xs"
                extraActions={
                  <Button
                    variant="bare"
                    disabled={busy}
                    onClick={() => {
                      if (!window.confirm(t("tasks.workspace.delete_confirm"))) return;
                      void run(async () => {
                        await deleteWorkspace(username, workspace.id);
                        onBack(null);
                      }, false);
                    }}
                    className="ml-auto px-3 py-1 text-xs text-red-600"
                  >
                    {t("tasks.workspace.delete")}
                  </Button>
                }
              >
                <input
                  value={nameDraft}
                  onChange={(event) => setNameDraft(event.target.value)}
                  maxLength={80}
                  aria-label={t("tasks.workspace.rename")}
                  className="min-w-0 flex-1 border border-slate-300 px-2 py-1 text-sm dark:border-slate-700 dark:bg-slate-950"
                />
              </CrudForm>
            </section>
          )}

          {isShared && workspace.role === "member" && (
            <Button
              variant="secondary"
              disabled={busy}
              onClick={() =>
                void run(async () => {
                  await leaveWorkspace(username, workspace.id);
                  onBack(null);
                }, false)
              }
              className="px-3 py-1 text-xs"
            >
              {t("tasks.workspace.leave")}
            </Button>
          )}
        </div>
    </div>
  );
}
