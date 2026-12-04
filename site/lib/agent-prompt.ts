// The prompt a person copies from the home page into their AI agent: install
// the CLI, sign in, and save the usage instructions. Those instructions are
// the snippet in docs/ai-agents.md, read at build time so the docs stay the
// single source.
import fs from "node:fs";
import path from "node:path";
import { type Lang, langs, site } from "./i18n";

const repo = path.resolve(process.cwd(), "..");

function snippet(lang: Lang): string {
  const file = lang === "zh" ? "docs/zh-CN/ai-agents.md" : "docs/ai-agents.md";
  const match = fs.readFileSync(path.join(repo, file), "utf8").match(/```markdown\n([\s\S]*?)\n```/);
  if (!match) throw new Error(`no markdown snippet in ${file}`);
  return match[1];
}

export function agentPrompt(lang: Lang): string {
  const l = langs[lang];
  const docs = `${site}${l.docsBase}ai-agents/`;
  if (lang === "zh") {
    return `帮我安装 vibetoken CLI，之后你就能用 VibeToken 帮我生成图像、视频、3D 模型和语音。

1. 按我的系统运行安装命令：
   - macOS 或 Linux：curl -fsSL ${site}/install.sh | bash
   - Windows（PowerShell）：irm ${site}/install.ps1 | iex
   然后运行 \`vibetoken version\` 确认安装成功。如果找不到命令，就用安装脚本输出的完整路径。

2. 登录。不要让我把 API key 粘贴到对话里。请让我在自己的终端里运行 \`vibetoken auth login\`（key 在 https://vibetoken.cn/api-key 创建，没有账号的话先在 ${l.ref} 注册）。如果你运行在拿不到系统钥匙串的沙箱里，就让我设置环境变量 VIBETOKEN_API_KEY。完成后运行 \`vibetoken auth status\` 确认。

3. 把下面这段加到这个项目的 AGENTS.md 里（如果项目用的是 CLAUDE.md 就加到 CLAUDE.md，两个都没有就新建 AGENTS.md）：

\`\`\`markdown
${snippet(lang)}
\`\`\`

完整文档：${docs}`;
  }
  return `Install the vibetoken CLI so you can generate images, video, 3D models, and speech with VibeToken for me.

1. Install it with the command for my system:
   - macOS or Linux: curl -fsSL ${site}/install.sh | bash
   - Windows (PowerShell): irm ${site}/install.ps1 | iex
   Then run \`vibetoken version\` to check that it works. If the command is not found, use the full path the installer printed.

2. Sign in. Don't ask me to paste my API key into this chat. Ask me to run \`vibetoken auth login\` in my own terminal (I can create a key at https://vibetoken.cn/api-key, and sign up at ${l.ref} if I don't have an account). If you run in a sandbox that can't reach my system keychain, ask me to set VIBETOKEN_API_KEY instead. Then run \`vibetoken auth status\` to confirm.

3. Add this to the project's AGENTS.md (or CLAUDE.md if that is what this project uses; create AGENTS.md if neither exists):

\`\`\`markdown
${snippet(lang)}
\`\`\`

Full docs: ${docs}`;
}
