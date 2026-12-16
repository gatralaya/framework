import { resolve } from "node:path";
import { discoverModules, writePrivateAppRegistry } from "./modules.mjs";

const modules = await discoverModules();
await writePrivateAppRegistry(
  modules,
  resolve(process.cwd(), "internal/modules/app/view/private-registry.generated.ts"),
);
