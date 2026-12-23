import { loadRole } from "./scripts/role";

export default loadRole("orchestrator", "Orchestrator", {
  toolNames: [
    "read_files",
    "code_search",
    "glob",
    "list_directory",
    "read_url",
    "web_search",
    "run_terminal_command",
    "spawn_agents",
    "skill",
    "think_deeply",
    "write_todos",
  ],
  spawnableAgents: ["gatra-feature-builder", "gatra-reviewer"],
});
