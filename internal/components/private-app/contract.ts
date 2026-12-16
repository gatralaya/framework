import type { ComponentType } from "react";

export type PrivateMount = "root" | "user";

export type PrivatePageProps = {
  username?: string;
  pathname: string;
  search: string;
  hash: string;
  navigate: (href: string) => void;
};

export type PrivateRouteRecord = {
  path: string;
  mount: PrivateMount;
  menuKey?: string;
  loadingFallback?: ComponentType<PrivatePageProps>;
  load?: () => Promise<{
    default: ComponentType<PrivatePageProps>;
  }>;
  loadPanel?: () => Promise<{
    default: ComponentType;
  }>;
};

export type PrivateAppContribution = {
  routes: PrivateRouteRecord[];
};
