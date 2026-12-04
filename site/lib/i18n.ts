// Copy for the home and docs pages in each language.
export type Lang = "en" | "zh";

const ref = "https://vibetoken.cn/ref/1a64d03b-c1cd-40e4-ac6d-267f48426b76";
export const github = "https://github.com/djyde/vibetoken-cli";
export const site = "https://vt-cli.lutaonan.com";


export const installCommands = {
  unix: "curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash",
  windows: "irm https://vt-cli.lutaonan.com/install.ps1 | iex",
  go: "go install github.com/djyde/vibetoken-cli/cmd/vibetoken@latest",
};

// Real runs of these prompts; the images in public/hero are their outputs.
export const demoRuns = [
  { prompt: "a paper boat on a still lake at dawn, film grain", id: "88f86396", ticks: ["pending 3s", "pending 6s", "success 9s"] },
  { prompt: "a ceramic teapot in a sunlit studio, minimal", id: "d36f9fa9", ticks: ["pending 3s", "pending 6s", "success 9s"] },
  { prompt: "a neon-lit Tokyo alley in the rain, cinematic", id: "fc9aec93", ticks: ["pending 3s", "pending 6s", "pending 9s", "success 12s"] },
];

const schemaSnippet = `$ vibetoken models schema bytedance/seedream-5.0-flash
FIELD          TYPE   REQUIRED  DEFAULT
prompt         text   required
aspect_ratio   enum   optional  "auto"
size           enum   optional  "2K"`;

const jsonSnippet = `$ vibetoken video get 00000000-… --json
{"error":{"exit_code":4,"status":404,…}}
$ echo $?
4`;

const waitSnippet = `$ vibetoken video wait 7f3c…
^C
error: stopped waiting for generation 7f3c…;
it keeps running on the server. Resume with:
vibetoken video wait 7f3c…`;

export const langs = {
  en: {
    html: "en",
    home: "/",
    docsBase: "/docs/",
    other: "zh" as Lang,
    otherLabel: "中文",
    ref,
    meta: {
      title: "vibetoken-cli: the CLI for VibeToken",
      description: "Generate images, video, 3D models, and speech with VibeToken from your terminal. Built for scripts and AI agents.",
    },
    nav: { docs: "Docs", github: "GitHub", install: "Install" },
    hero: {
      title: { before: "The CLI for ", after: "" },
      description: "Generate images, video, 3D models, and speech from your terminal. Built for scripts and AI agents.",
      primary: "Install the CLI",
      alts: ["A paper boat on a still lake at dawn", "A ceramic teapot in a sunlit studio", "A neon-lit Tokyo alley in the rain"],
    },
    demo: {
        title: "Two ways to use it",
        description: "Run it yourself in a terminal, or let an AI agent call it for you.",
        terminalBody: "Type a command, get a file on disk.",
        chatBody: "Your agent reads the schema, passes your photos as references, and shows you the result.",
      label: "Two ways to use vibetoken",
      terminalTab: "In your terminal",
      chatTab: "From an AI agent",
      chatBar: "Agent",
      ask: "Thinking about buying this sofa. How would it look against the empty wall in my living room?",
      running: "Running a command",
      ran: "Ran a command",
      editPrompt: "put the sofa from image 2 against the empty wall in image 1, same light and angle",
      reply: "Here it is against the empty wall. It fits the space between the plant and the corner, and the oak legs match your floor.",
      roomAlt: "A living room with an empty white wall",
      sofaAlt: "A grey boucle sofa with oak legs",
      resultAlt: "The same living room with the grey sofa against the wall",
    },
    install: {
      title: "Install in one command",
      description: "A single binary for macOS, Linux, and Windows. No runtime to set up.",
      tabsLabel: "Platform",
      tabs: { unix: "macOS and Linux", windows: "Windows", go: "Go" },
      windowsNote: "Run it in PowerShell.",
    },
    features: {
      title: "Built for scripts and agents",
      description: "Every command works the same for a person at a terminal and a program reading its output.",
      items: [
        { title: "Every model", description: "Images, video, 3D, and speech in one CLI. Any model's parameters are one command away.", code: schemaSnippet },
        { title: "Agent friendly", description: "JSON on request, stable exit codes, dry runs, and a machine-readable command list.", code: jsonSnippet },
        { title: "Safe by default", description: "Keys live in your keychain. Retries never charge twice. Ctrl-C never cancels a task.", code: waitSnippet },
      ],
    },
    start: {
      title: "From key to image in three commands",
      description: "Save your key once, look up a model's parameters, then generate. The CLI waits for the task and downloads the result.",
      link: "Read the quickstart",
      file: "Quick start",
      code: `# save your API key in the system keychain
vibetoken auth login

# find a model and see its parameters
vibetoken models list --modality image
vibetoken models schema bytedance/seedream-5.0-flash

# generate, wait, and download
vibetoken image create -m bytedance/seedream-5.0-flash \\
    "a red apple" --dir ./out`,
    },
    cta: {
      title: "Generate your first image",
      description: "Install the CLI, save your VibeToken key, and run one command.",
      primary: "Read the docs",
      secondary: "View on GitHub",
    },
    agentInstall: {
      button: "Install with your agent",
      title: "Install with your agent",
      description: "Paste this prompt into your AI agent. It installs the CLI, helps you sign in, and learns how to use it.",
      works: "Works with Claude Code, Codex, Cursor, and other agents that can run commands.",
      copy: "Copy prompt",
    },
    sponsor: { label: "Sponsored by", description: "Your AI quotas on iPhone and Android" },
    footer: { vibetoken: "VibeToken" },
    docs: { title: "Docs", onThisPage: "On this page", backToTop: "Back to top", previous: "Previous", next: "Next", edit: "Edit this page on GitHub" },
  },
  zh: {
    html: "zh-CN",
    home: "/zh/",
    docsBase: "/zh/docs/",
    other: "en" as Lang,
    otherLabel: "English",
    ref,
    meta: {
      title: "vibetoken-cli：VibeToken 的 CLI",
      description: "在终端里用 VibeToken 生成图像、视频、3D 模型和语音。为脚本和 AI agent 设计。",
    },
    nav: { docs: "文档", github: "GitHub", install: "安装" },
    hero: {
      title: { before: "", after: " 的 CLI" },
      description: "在终端里生成图像、视频、3D 模型和语音。为脚本和 AI agent 设计。",
      primary: "安装 CLI",
      alts: ["黎明时静谧湖面上的纸船", "阳光下工作室里的陶瓷茶壶", "雨中霓虹闪烁的东京小巷"],
    },
    demo: {
        title: "两种用法",
        description: "自己在终端里运行，或者让 AI agent 替你调用。",
        terminalBody: "输入一条命令，文件就保存到磁盘上。",
        chatBody: "agent 先读参数，再把你的照片作为参考图传进去，最后把结果给你看。",
      label: "使用 vibetoken 的两种方式",
      terminalTab: "在终端里",
      chatTab: "交给 AI agent",
      chatBar: "Agent",
      ask: "在考虑买这张沙发，放到我家客厅那面空墙前会是什么样？",
      running: "正在运行命令",
      ran: "运行了命令",
      editPrompt: "put the sofa from image 2 against the empty wall in image 1, same light and angle",
      reply: "放好了，就在那面空墙前。绿植和墙角之间刚好放得下，橡木腿和你家地板也很搭。",
      roomAlt: "有一面空白墙的客厅",
      sofaAlt: "一张橡木腿的灰色羊羔绒沙发",
      resultAlt: "同一个客厅，灰色沙发靠墙摆放",
    },
    install: {
      title: "一条命令安装",
      description: "macOS、Linux 和 Windows 上都是一个独立的可执行文件，不需要安装运行时。",
      tabsLabel: "平台",
      tabs: { unix: "macOS 和 Linux", windows: "Windows", go: "Go" },
      windowsNote: "在 PowerShell 中运行。",
    },
    features: {
      title: "为脚本和 agent 设计",
      description: "每条命令对终端前的人和读取输出的程序都一样好用。",
      items: [
        { title: "所有模型", description: "图像、视频、3D 和语音都在一个 CLI 里，任何模型的参数一条命令就能查到。", code: schemaSnippet },
        { title: "适合 agent", description: "可选 JSON 输出、固定的退出码、dry run，以及机器可读的命令列表。", code: jsonSnippet },
        { title: "默认安全", description: "key 存在系统钥匙串里。重试不会重复扣费。Ctrl-C 不会取消任务。", code: waitSnippet },
      ],
    },
    start: {
      title: "三条命令，从 key 到图片",
      description: "保存一次 key，查一下模型参数，然后生成。CLI 会等待任务完成并下载结果。",
      link: "阅读快速上手",
      file: "快速开始",
      code: `# 把 API key 保存到系统钥匙串
vibetoken auth login

# 找模型，看参数
vibetoken models list --modality image
vibetoken models schema bytedance/seedream-5.0-flash

# 生成、等待并下载
vibetoken image create -m bytedance/seedream-5.0-flash \\
    "a red apple" --dir ./out`,
    },
    cta: {
      title: "生成你的第一张图片",
      description: "安装 CLI，保存 VibeToken key，然后运行一条命令。",
      primary: "阅读文档",
      secondary: "在 GitHub 上查看",
    },
    agentInstall: {
      button: "让 AI agent 安装",
      title: "让 AI agent 安装",
      description: "把这段 prompt 粘贴给你的 AI agent。它会安装 CLI、帮你登录，并学会怎么使用。",
      works: "适用于 Claude Code、Codex、Cursor 等能运行命令的 agent。",
      copy: "复制 prompt",
    },
    sponsor: { label: "赞助商", description: "在 iPhone 和 Android 上显示你的 AI 额度" },
    footer: { vibetoken: "VibeToken" },
    docs: { title: "文档", onThisPage: "本页内容", backToTop: "回到顶部", previous: "上一页", next: "下一页", edit: "在 GitHub 上编辑此页" },
  },
};

export type Copy = (typeof langs)["en"];
