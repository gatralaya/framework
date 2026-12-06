import { createRoot } from "react-dom/client";
import { AuthPage, LoginPage } from "../App";
import { PageTitle, SiteShell } from "../../../../modules/index/view/shell";
import { t } from "../../../../modules/index/view/i18n";
import { useCurrentUser, UserMenu } from "../../../../components/user-menu";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

// AuthRoot menyatukan state sesi header dan kartu auth, sehingga avatar
// langsung muncul/hilang saat login atau logout tanpa reload.
function AuthRoot() {
  const [user, setUser, loading] = useCurrentUser();
  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.auth")}</PageTitle>}
      headerTrailing={<UserMenu user={user} loading={loading} />}
    >
      <AuthPage user={user} loading={loading} onUserChange={setUser} />
    </SiteShell>
  );
}

createRoot(rootEl).render(
  window.location.pathname === "/login" ? <LoginPage /> : <AuthRoot />,
);
