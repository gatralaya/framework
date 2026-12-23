/**
 * Adapter role Freebuff -> OpenCode.
 *
 * Sumber kebenaran instruksi adalah `.opencode/agents/<role>.md` dan skill
 * yang dirujuknya di `.opencode/skills/`. File ini hanya menerjemahkan format
 * role prompt menjadi AgentDefinition yang dipahami Freebuff, tanpa
 * menduplikasi aturan.
 */
import fs from "fs";
import path from "path";

const repoRoot = path.resolve(import.meta.dir, "..", "..");

type RoleOptions = {
  toolNames: string[];
  spawnableAgents?: string[];
};

export function loadRole(role: string, displayName: string, options: RoleOptions) {
  const filePath = path.join(repoRoot, ".opencode", "agents", `${role}.md`);
  const raw = fs.readFileSync(filePath, "utf8");
  const frontmatterMatch = raw.match(/^---\r?\n([\s\S]*?)\r?\n---\r?\n?/);
  const frontmatter = frontmatterMatch ? frontmatterMatch[1] : "";
  const body = (frontmatterMatch ? raw.slice(frontmatterMatch[0].length) : raw).trim();
  const description =
    frontmatter.match(/^description:\s*(.+)$/m)?.[1]?.trim() ?? displayName;

  return {
    id: `gatra-${role}`,
    displayName,
    model: process.env.GATRA_FREEBUFF_AGENT_MODEL || "deepseek/deepseek-v4-flash",
    spawnerPrompt: description,
    instructionsPrompt: body,
    inputSchema: {
      prompt: {
        type: "string",
        description: "Tugas atau pertanyaan untuk role ini",
      },
    },
    toolNames: options.toolNames,
    ...(options.spawnableAgents ? { spawnableAgents: options.spawnableAgents } : {}),
  };
}
