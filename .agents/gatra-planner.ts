import { loadRole } from "./scripts/role";

export default loadRole("planner", "Planner", {
  toolNames: [
    "read_files",
    "code_search",
    "glob",
    "list_directory",
    "read_url",
    "web_search",
    "run_terminal_command",
    "ask_user",
    "skill",
    "think_deeply",
    "write_todos",
  ],
});
