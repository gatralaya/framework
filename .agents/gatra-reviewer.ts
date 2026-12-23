import { loadRole } from "./scripts/role";

export default loadRole("reviewer", "Reviewer", {
  toolNames: [
    "read_files",
    "code_search",
    "glob",
    "list_directory",
    "read_url",
    "web_search",
    "run_terminal_command",
    "skill",
    "think_deeply",
  ],
});
