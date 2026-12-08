import { useEffect, useState } from "react";
import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";
import { Card } from "../../../../components/card";
import { acceptWorkspaceInvitation, previewInvitation } from "../api";
import type { InvitationDetails, Workspace } from "../types";

type Props = {
  username: string;
  invitationID: string;
  token: string;
  onAccepted: (workspace: Workspace) => void;
  onBack: () => void;
};

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

export function InvitationAcceptance({
  username,
  invitationID,
  token,
  onAccepted,
  onBack,
}: Props) {
  const [details, setDetails] = useState<InvitationDetails | null>(null);
  const [workspace, setWorkspace] = useState<Workspace | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    setDetails(null);
    setWorkspace(null);
    void previewInvitation(username, invitationID, token)
      .then((data) => {
        if (active) setDetails(data.invitation);
      })
      .catch((err: unknown) => {
        if (active) {
          setError(errorMessage(err, t("workspaces.invitation.error_load")));
        }
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [username, invitationID, token]);

  const accept = async () => {
    setBusy(true);
    setError("");
    try {
      const data = await acceptWorkspaceInvitation(username, invitationID, token);
      setWorkspace(data.workspace);
    } catch (err: unknown) {
      setError(errorMessage(err, t("workspaces.invitation.error_accept")));
    } finally {
      setBusy(false);
    }
  };

  if (loading) {
    return (
      <Card role="status" aria-busy="true" className="text-sm text-slate-500 dark:text-slate-400">
        {t("tasks.workspace.loading")}
      </Card>
    );
  }

  if (workspace) {
    return (
      <Card className="space-y-3">
        <h1 className="text-base font-semibold">{t("workspaces.invitation.accepted")}</h1>
        <Button onClick={() => onAccepted(workspace)} className="px-3 py-1 text-xs">
          {t("workspaces.invitation.open")}
        </Button>
      </Card>
    );
  }

  if (!details) {
    return (
      <Card className="space-y-3">
        <p role="alert" className="text-sm text-red-600 dark:text-red-400">
          {error || t("workspaces.invitation.error_load")}
        </p>
        <Button variant="bare" onClick={onBack} className="border border-slate-300 px-2 py-1 text-xs dark:border-slate-700">
          ← {t("workspaces.back")}
        </Button>
      </Card>
    );
  }

  if (details.status !== "pending") {
    return (
      <Card className="space-y-3">
        <p role="alert" className="text-sm text-slate-600 dark:text-slate-300">
          {t("workspaces.invitation.not_pending")}
        </p>
        <Button variant="bare" onClick={onBack} className="border border-slate-300 px-2 py-1 text-xs dark:border-slate-700">
          ← {t("workspaces.back")}
        </Button>
      </Card>
    );
  }

  return (
    <Card as="section" className="space-y-3">
      <div className="space-y-1">
        <h1 className="text-base font-semibold">
          {t("workspaces.invitation.heading", { workspace: details.workspace_name })}
        </h1>
        <p className="text-sm text-slate-600 dark:text-slate-300">
          {t("workspaces.invitation.body", {
            inviter: details.invited_by?.email ?? "-",
            email: details.email,
            workspace: details.workspace_name,
          })}
        </p>
      </div>
      {error && (
        <p role="alert" className="text-xs text-red-600 dark:text-red-400">
          {error}
        </p>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <Button onClick={() => void accept()} disabled={busy} className="px-3 py-1 text-xs">
          {busy ? t("workspaces.invitation.accepting") : t("workspaces.invitation.accept")}
        </Button>
        <Button variant="bare" onClick={onBack} className="border border-slate-300 px-2 py-1 text-xs dark:border-slate-700">
          ← {t("workspaces.back")}
        </Button>
      </div>
    </Card>
  );
}
