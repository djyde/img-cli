// Copy for the home and docs pages in each language.
export type Lang = "en" | "zh";

const ref = "https://vibetoken.cn/ref/1a64d03b-c1cd-40e4-ac6d-267f48426b76";
export const github = "https://github.com/djyde/vibetoken-cli";
export const site = "https://vt-cli.lutaonan.com";

export const installCommands = {
  unix: "curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash",
  windows: "irm https://vt-cli.lutaonan.com/install.ps1 | iex",
  go: "go install github.com/djyde/vibetoken-cli/cmd/imgplug@latest",
};

// Real runs of these prompts; the images in public/hero are their outputs.
// The ticks are the lines imgplug prints while it waits.
export const demoRuns = [
  { prompt: "a paper boat on a still lake at dawn, film grain", id: "88f86396a1c4", ticks: ["submitted image task 88f86396a1c4", "88f86396a1c4: succeeded after 9s"] },
  { prompt: "a ceramic teapot in a sunlit studio, minimal", id: "d36f9fa90e27", ticks: ["submitted image task d36f9fa90e27", "d36f9fa90e27: succeeded after 9s"] },
  { prompt: "a neon-lit Tokyo alley in the rain, cinematic", id: "fc9aec93b85d", ticks: ["submitted image task fc9aec93b85d", "fc9aec93b85d: succeeded after 12s"] },
];

// A shortened providers/grsai.toml.
export const pluginCode = `schema = 1
name = "grsai"
base_url = "https://grsaiapi.com"

[apis.generate]
submit = "POST /v1/api/generate"
poll = "GET /v1/api/result?id={{urlquery .RawID}}"
body = '''
{
  "model": {{json .Model}},
  "prompt": {{json .Prompt}},
  "aspectRatio": {{json .Aspect}},
  "imageSize": {{json .Size}},
}
'''

[apis.generate.result]
id = "id"
status = "status"
done = ["succeeded"]
failed = ["failed", "violation"]
outputs = "results[].url"

[[models]]
id = "nano-banana-2.1"
kind = "image"
api = "generate"
supports = { aspect = ["1:1", "16:9", "9:16"], size = ["1K", "2K", "4K"] }`;

const providerSlugs = ["vibetoken", "routerbase", "grsai", "laozhang"] as const;

export const langs = {
  en: {
    html: "en",
    home: "/",
    docsBase: "/docs/",
    other: "zh" as Lang,
    otherLabel: "中文",
    ref,
    meta: {
      title: "imgplug — A universal CLI for image, video, and audio",
      description: "A plugin-based CLI for generating images, video, and audio across any AI provider, via Claude Code, Codex, Cursor, or your terminal.",
    },
    nav: { docs: "Docs", plugins: "Plugins", github: "GitHub", install: "Install" },
    hero: {
      title: "A universal CLI for image, video, and audio",
      description: "Generate images, video, and audio through any AI provider. Use it via Claude Code, Codex, or Cursor, or directly in your terminal.",
      primary: "Get started",
      alts: ["A paper boat on a still lake at dawn", "A ceramic teapot in a sunlit studio", "A neon-lit Tokyo alley in the rain"],
    },
    demo: {
      title: "Two ways to use it",
      description: "Ask your AI assistant in plain language, or run the command yourself.",
      terminalBody: "One command with consistent flags across providers. Output saves directly to disk.",
      chatBody: "Attach reference images and describe the result. Your assistant checks the model options and runs imgplug.",
      label: "Two ways to use imgplug",
      terminalTab: "In the terminal",
      chatTab: "With an AI assistant",
      chatBar: "Assistant",
      ask: "Thinking about buying this sofa. How would it look against the empty wall in my living room?",
      checking: "Checking model options",
      checked: "Checked model options",
      running: "Generating image",
      ran: "Generated image",
      editPrompt: "put the sofa from image 2 against the empty wall in image 1, same light and angle",
      reply: "Here it is against the empty wall. It fits between the plant and the corner, and the oak legs match the floor.",
      roomAlt: "A living room with an empty white wall",
      sofaAlt: "A grey boucle sofa with oak legs",
      resultAlt: "The same living room with the grey sofa against the wall",
    },
    services: {
      title: "Any provider, via plugins",
      description: "Install a plugin for the service you use, or add your own. Commands and workflows stay the same when you switch.",
      cards: [
        { slug: providerSlugs[0], name: "VibeToken", body: "Image, video, and speech models from many labs. Billed in CNY." },
        { slug: providerSlugs[1], name: "RouterBase", body: "VibeToken's international service. Billed in USD." },
        { slug: providerSlugs[2], name: "Grsai", body: "Nano Banana image models with fast mainland China access." },
        { slug: providerSlugs[3], name: "LaoZhang API", body: "Gemini, GPT Image, and MiniMax video in one account." },
      ],
      own: { slug: "your-provider", name: "Other providers", body: "Any API can be added with a single TOML plugin. See below." },
    },
    features: {
      title: "Built-in safeguards",
      description: "Validation, credential storage, and task tracking work the same across every plugin.",
      items: [
        { title: "Pre-flight validation", description: "Each model declares its supported options. Unsupported values are rejected locally before any paid request is sent." },
        { title: "System keychain storage", description: "API keys are stored per provider in your operating system's keychain, never in plaintext files or chat history." },
        { title: "Local output and resumable tasks", description: "Files save directly to disk. Long video jobs continue on the provider if you close the terminal and can be fetched later." },
      ],
    },
    start: {
      title: "Get started",
      description: "Your AI assistant can install imgplug and configure your provider for you.",
      link: "Quickstart guide",
      steps: [
        { title: "Paste the setup prompt", body: "Copy the prompt into Claude Code, Codex, or Cursor. It installs imgplug and saves the usage instructions." },
        { title: "Add a provider and sign in", body: "Choose a provider plugin and run the login command in your terminal. Keys stay in your OS keychain." },
        { title: "Generate", body: "Describe the image, video, or audio you need. imgplug runs the request and saves the file locally." },
      ],
    },
    install: {
      title: "Install manually",
      description: "Single binary for macOS, Windows, and Linux. No runtime required.",
      tabsLabel: "Platform",
      tabs: { unix: "macOS & Linux", windows: "Windows", go: "Go" },
      windowsNote: "Run in PowerShell.",
    },
    plugins: {
      title: "For developers: write a plugin in one file",
      description: "Each provider plugin is a single TOML file defining endpoints, request templates, and output paths. No code to compile, easy to share.",
      points: [
        "Map the provider's request JSON to imgplug's template fields.",
        "Declare per-model flags so invalid requests fail before billing.",
        "Reuse built-in OpenAI and Gemini protocols for compatible APIs.",
      ],
      write: "Write a plugin",
      use: "Using plugins",
      file: "grsai.toml",
    },
    cta: {
      title: "Get started with imgplug",
      description: "Install via your assistant or terminal, add a provider plugin, and generate.",
      primary: "Read the docs",
      secondary: "Write a plugin",
    },
    agentInstall: {
      button: "Install with your assistant",
      title: "Install with your assistant",
      description: "Paste this prompt into Claude Code, Codex, or Cursor to install imgplug and configure your provider.",
      works: "Works with Claude Code, Codex, Cursor, and any assistant that can run commands.",
      copy: "Copy prompt",
    },
    sponsor: { label: "Sponsored by", description: "Your AI quotas on iPhone and Android" },
    docs: {
      title: "Docs",
      onThisPage: "On this page",
      backToTop: "Back to top",
      previous: "Previous",
      next: "Next",
      edit: "Edit this page on GitHub",
      groups: { start: "Getting started", concepts: "Concepts", guides: "Guides", plugins: "Plugins", commands: "Commands", resources: "Resources" },
    },
  },
  zh: {
    html: "zh-CN",
    home: "/zh/",
    docsBase: "/zh/docs/",
    other: "en" as Lang,
    otherLabel: "English",
    ref,
    meta: {
      title: "imgplug — 图像、视频、音频的通用 CLI",
      description: "插件化的图像、视频与音频生成 CLI，支持任意 AI provider，可通过 Claude Code、Codex、Cursor 或终端使用。",
    },
    nav: { docs: "文档", plugins: "插件", github: "GitHub", install: "安装" },
    hero: {
      title: "图像、视频、音频的通用 CLI",
      description: "支持任意 AI provider，每家服务通过一个插件接入。可通过 Claude Code、Codex、Cursor 对话调用，也可以在终端直接使用。",
      primary: "开始使用",
      alts: ["黎明时静谧湖面上的纸船", "阳光下工作室里的陶瓷茶壶", "雨中霓虹闪烁的东京小巷"],
    },
    demo: {
      title: "两种使用方式",
      description: "通过 AI 助手自然语言调用，或者在终端里直接运行命令。",
      terminalBody: "跨 provider 统一的命令与参数，生成结果直接保存到本地。",
      chatBody: "附上参考图并说明需求，助手会自动确认模型参数、调用 imgplug 并返回结果。",
      label: "使用 imgplug 的两种方式",
      terminalTab: "在终端中使用",
      chatTab: "通过 AI 助手",
      chatBar: "助手",
      ask: "想买这张沙发，帮我看看摆在客厅那面空墙前是什么效果？",
      checking: "查看模型参数",
      checked: "已确认模型参数",
      running: "正在生成图片",
      ran: "已生成图片",
      editPrompt: "put the sofa from image 2 against the empty wall in image 1, same light and angle",
      reply: "已放到空墙前。尺寸刚好在绿植和墙角之间，橡木腿和地板色调一致。",
      roomAlt: "有一面空白墙的客厅",
      sofaAlt: "一张橡木腿的灰色羊羔绒沙发",
      resultAlt: "同一个客厅，灰色沙发靠墙摆放",
    },
    services: {
      title: "通过插件支持任意 provider",
      description: "按需安装对应 provider 的插件，或接入自己的服务。切换 provider 时，命令和使用方式保持不变。",
      cards: [
        { slug: providerSlugs[0], name: "VibeToken", body: "聚合多家主流图像、视频与语音模型，人民币计费。" },
        { slug: providerSlugs[1], name: "RouterBase", body: "VibeToken 国际版，美元计费。" },
        { slug: providerSlugs[2], name: "Grsai", body: "Nano Banana 图像模型，国内访问稳定快速。" },
        { slug: providerSlugs[3], name: "老张 API", body: "同一账号支持 Gemini、GPT Image 与 MiniMax 视频。" },
      ],
      own: { slug: "your-provider", name: "其他 provider", body: "任意 API 都可通过单个 TOML 插件接入，见下文。" },
    },
    features: {
      title: "内置保障",
      description: "参数校验、密钥管理与任务追踪由 imgplug 统一处理，适用于所有插件。",
      items: [
        { title: "请求前校验参数", description: "每个模型声明支持的参数与取值范围。参数不合规会在本地直接报错，避免无效扣费。" },
        { title: "系统钥匙串存放密钥", description: "各 provider API key 独立存放在系统钥匙串中，不以明文写入文件，也不出现在聊天记录里。" },
        { title: "结果落盘，长任务可续接", description: "输出文件直接保存到本地。耗时的视频任务在关闭窗口后仍于服务端运行，后续可随时取回。" },
      ],
    },
    start: {
      title: "开始使用",
      description: "可交由 AI 助手自动完成安装与配置。",
      link: "快速上手文档",
      steps: [
        { title: "发送安装提示", body: "将下方提示词发给 Claude Code、Codex 或 Cursor，自动安装 imgplug 并写入调用说明。" },
        { title: "添加 provider 并登录", body: "选择 provider 插件，按提示在本地终端完成登录。API key 存入系统钥匙串，不经过对话。" },
        { title: "开始生成", body: "直接说明要生成的图像、视频或音频，结果自动保存到本地目录。" },
      ],
    },
    install: {
      title: "手动安装",
      description: "独立可执行文件，支持 macOS、Windows 和 Linux，无需额外运行时。",
      tabsLabel: "平台",
      tabs: { unix: "macOS 与 Linux", windows: "Windows", go: "Go" },
      windowsNote: "在 PowerShell 中运行。",
    },
    plugins: {
      title: "开发者：单文件编写插件",
      description: "每个 provider 插件对应一个 TOML 文件，定义接口地址、请求模板与输出字段即可，无需编写代码或编译。",
      points: [
        "参照 provider 接口文档填写请求模板，并映射到 imgplug 字段。",
        "声明各模型支持的参数与取值，在发起付费请求前完成校验。",
        "兼容 OpenAI 或 Gemini 协议的服务可直接复用内置协议。",
      ],
      write: "编写插件",
      use: "插件文档",
      file: "grsai.toml",
    },
    cta: {
      title: "开始使用 imgplug",
      description: "通过 AI 助手或终端安装，添加 provider 插件即可使用。",
      primary: "阅读文档",
      secondary: "编写插件",
    },
    agentInstall: {
      button: "让 AI 助手安装",
      title: "让 AI 助手安装",
      description: "将以下提示词粘贴给 Claude Code、Codex 或 Cursor，自动安装 imgplug 并完成 provider 配置。",
      works: "支持 Claude Code、Codex、Cursor 等可执行命令的 AI 助手。",
      copy: "复制提示词",
    },
    sponsor: { label: "赞助商", description: "在 iPhone 和 Android 上显示你的 AI 额度" },
    docs: {
      title: "文档",
      onThisPage: "本页内容",
      backToTop: "回到顶部",
      previous: "上一页",
      next: "下一页",
      edit: "在 GitHub 上编辑此页",
      groups: { start: "开始", concepts: "概念", guides: "指南", plugins: "插件", commands: "命令", resources: "资源" },
    },
  },
};

export type Copy = (typeof langs)["en"];
