import { createRoot } from "react-dom/client";
import { useEffect } from "react";
import { AuthPage, LoginPage } from "../App";
import { PageTitle, SiteShell } from "../../../../modules/app/view/shell";
import { t } from "../../../../modules/app/view/i18n";
import { useCurrentUser, UserMenu } from "../../../../components/user-menu";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

// AuthRoot menyatukan state sesi header dan kartu auth, sehingga avatar
// langsung muncul/hilang saat login atau logout tanpa reload.
function AuthRoot() {
  const [user, setUser, loading] = useCurrentUser();
  useEffect(() => {
    if (!user) return;
    if (window.location.pathname === "/auth") {
      window.history.replaceState(
        null,
        "",
        `/${user.email}/auth${window.location.search}${window.location.hash}`,
      );
    }
  }, [user]);
  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.auth")}</PageTitle>}
      username={user?.email}
      displayName={user?.display_name}
      headerTrailing={<UserMenu user={user} loading={loading} />}
      showHeaderPreferencesControls={!user}
      showControlPanelPreferencesControls={!user}
    >
      <AuthPage user={user} loading={loading} onUserChange={setUser} />
    </SiteShell>
  );
}

createRoot(rootEl).render(
  window.location.pathname === "/login" ? <LoginPage /> : <AuthRoot />,
);
