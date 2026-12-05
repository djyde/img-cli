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

// The same command against three providers; only -m changes.
const anyProviderCode = `imgplug image -m vibetoken:bytedance/seedream-5.0-flash "a fox" --aspect 16:9
imgplug image -m grsai:nano-banana-2.1                  "a fox" --aspect 16:9
imgplug image -m laozhang:gemini-nano-banana-2.1        "a fox" --aspect 16:9
imgplug image -m acme:pic-1                             "a fox" --aspect 16:9   # your own plugin`;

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

const checkSnippet = `$ imgplug video -m laozhang:MiniMax-H3 "a cat" \\
    --resolution 1080p
error: laozhang:MiniMax-H3: --resolution 1080p is not
supported; use one of: 768p, 2k
$ echo $?
2`;

const jsonSnippet = `$ imgplug task get 272c496cf2cc --json
{"id":"272c496cf2cc","provider":"vibetoken",
 "status":"succeeded","outputs":[{"url":"…"}],
 "cost":{"amount":0.084,"currency":"CNY"}}`;

const waitSnippet = `$ imgplug task wait 8a1c2e44b0f1
^C
error: stopped waiting for task 8a1c2e44b0f1;
it keeps running on the provider. Resume with:
imgplug task wait 8a1c2e44b0f1`;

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
      title: "imgplug: one CLI for every image, video, and speech API",
      description: "Generate images, video, and speech with any vendor from one command line. Each vendor is a plugin: a single TOML file you can install, share, or write yourself.",
    },
    nav: { docs: "Docs", plugins: "Plugins", github: "GitHub", install: "Install" },
    hero: {
      title: "One CLI for every image, video, and speech API",
      description: "The same commands and flags for every vendor. Each vendor is a plugin: one TOML file you can install, share, or write yourself.",
      primary: "Install the CLI",
      alts: ["A paper boat on a still lake at dawn", "A ceramic teapot in a sunlit studio", "A neon-lit Tokyo alley in the rain"],
    },
    anyProvider: {
      title: "Same command, any provider",
      description: "Learn the flags once. Moving a job to another vendor means changing -m, and nothing else: not your script, not your agent's instructions.",
      file: "Terminal",
      code: anyProviderCode,
    },
    demo: {
      title: "Two ways to use it",
      description: "Run it yourself in a terminal, or let an AI agent call it for you.",
      terminalBody: "Type a command, get a file on disk.",
      chatBody: "Your agent checks what the model accepts, passes your photos as references, and shows you the result.",
      label: "Two ways to use imgplug",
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
    plugins: {
      title: "Providers are plugins",
      description: "A provider is one TOML file. It says where the API is, renders the request from a template, and says where the answer is. No code, nothing to compile.",
      points: [
        "Copy the request from the vendor's docs and fill in imgplug's fields.",
        "Declare each model's flags, so bad values fail before a paid request.",
        "Point standard APIs at built-in OpenAI and Gemini protocols instead.",
        "Install from a name, a file, or a URL. Share it like any file.",
      ],
      write: "Write a provider",
      use: "Using providers",
      file: "grsai.toml",
      cardsTitle: "Official plugins",
      cards: [
        { slug: providerSlugs[0], vendor: "VibeToken", body: "Image, video, and speech. Models and their flags come from the API." },
        { slug: providerSlugs[1], vendor: "RouterBase", body: "VibeToken's international service, priced in USD. Extends vibetoken." },
        { slug: providerSlugs[2], vendor: "Grsai", body: "Nano Banana image models, with a mainland China host." },
        { slug: providerSlugs[3], vendor: "LaoZhang API", body: "Gemini, GPT Image, Muse, and MiniMax H3, through built-in protocols." },
      ],
      own: { slug: "your-vendor", vendor: "Any vendor", body: "Write one TOML file and install it with provider add." },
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
      description: "imgplug owns everything around the request, so every plugin gets it for free.",
      items: [
        { title: "Checked before it's sent", description: "Every model declares the flags and values it accepts. A wrong value fails at once, with the allowed values, and exit code 2.", code: checkSnippet },
        { title: "One output for every vendor", description: "The same task JSON, statuses, and exit codes whichever plugin ran it. An agent learns them once.", code: jsonSnippet },
        { title: "Safe by default", description: "Keys live in your keychain, one per provider. Submits are never blindly retried. Ctrl-C never cancels a task.", code: waitSnippet },
      ],
    },
    start: {
      title: "From install to image in four commands",
      description: "Add a provider, save its key, see what a model takes, then generate. imgplug waits for the task and saves the result.",
      link: "Read the quickstart",
      file: "Quick start",
      code: `# install a provider plugin and save its key
imgplug provider add vibetoken
imgplug provider login vibetoken

# see which flags a model accepts
imgplug models show vibetoken:bytedance/seedream-5.0-flash

# generate, wait, and save
imgplug image -m vibetoken:bytedance/seedream-5.0-flash \\
    "a red apple" --aspect 1:1 -o out/`,
    },
    cta: {
      title: "Bring your own vendor",
      description: "Install the CLI, add a provider, or write a plugin for the API you already use.",
      primary: "Read the docs",
      secondary: "Write a provider",
    },
    agentInstall: {
      button: "Install with your agent",
      title: "Install with your agent",
      description: "Paste this prompt into your AI agent. It installs the CLI, helps you add a provider and sign in, and learns how to use it.",
      works: "Works with Claude Code, Codex, Cursor, and other agents that can run commands.",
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
      groups: { start: "Get started", use: "Use", plugins: "Plugins", reference: "Reference" },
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
      title: "imgplug：一个 CLI，接入所有图像、视频和语音 API",
      description: "用同一套命令行调用任意厂商的图像、视频和语音生成。每家厂商是一个插件：一个 TOML 文件，可以安装、分享，也可以自己写。",
    },
    nav: { docs: "文档", plugins: "插件", github: "GitHub", install: "安装" },
    hero: {
      title: "一个 CLI，接入所有图像、视频和语音 API",
      description: "每家厂商都用同一套命令和参数。每家厂商是一个插件：一个 TOML 文件，可以安装、分享，也可以自己写。",
      primary: "安装 CLI",
      alts: ["黎明时静谧湖面上的纸船", "阳光下工作室里的陶瓷茶壶", "雨中霓虹闪烁的东京小巷"],
    },
    anyProvider: {
      title: "同一条命令，任意 provider",
      description: "参数只学一次。把任务换到另一家厂商，只改 -m，脚本和 agent 的说明都不用动。",
      file: "终端",
      code: anyProviderCode.replace("# your own plugin", "# 你自己写的插件"),
    },
    demo: {
      title: "两种用法",
      description: "自己在终端里运行，或者让 AI agent 替你调用。",
      terminalBody: "输入一条命令，文件就保存到磁盘上。",
      chatBody: "agent 先查模型支持哪些参数，再把你的照片作为参考图传进去，最后把结果给你看。",
      label: "使用 imgplug 的两种方式",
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
    plugins: {
      title: "provider 就是插件",
      description: "一个 provider 就是一个 TOML 文件：写明 API 在哪里，用模板渲染请求，再写明结果在响应的哪里。不写代码，也不用编译。",
      points: [
        "从厂商文档里复制请求示例，把值换成 imgplug 的字段。",
        "声明每个模型支持的参数，取值不对在付费请求之前就会报错。",
        "标准接口直接用内置的 OpenAI 和 Gemini 协议，不用写模板。",
        "用名字、本地文件或 URL 安装，像普通文件一样分享。",
      ],
      write: "编写 provider",
      use: "使用 provider",
      file: "grsai.toml",
      cardsTitle: "官方插件",
      cards: [
        { slug: providerSlugs[0], vendor: "VibeToken", body: "图像、视频和语音。模型列表和参数从接口读取。" },
        { slug: providerSlugs[1], vendor: "RouterBase", body: "VibeToken 的海外服务，以美元计价。继承 vibetoken。" },
        { slug: providerSlugs[2], vendor: "Grsai", body: "Nano Banana 图像模型，有国内节点。" },
        { slug: providerSlugs[3], vendor: "老张 API", body: "Gemini、GPT Image、Muse 和 MiniMax H3，大多走内置协议。" },
      ],
      own: { slug: "your-vendor", vendor: "任意厂商", body: "写一个 TOML 文件，用 provider add 安装。" },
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
      description: "请求之外的事都由 imgplug 负责，每个插件都能直接用上。",
      items: [
        { title: "发送前先检查", description: "每个模型都声明了支持的参数和取值。取值不对会立刻报错，列出可选值，退出码为 2。", code: checkSnippet },
        { title: "所有厂商同一种输出", description: "无论哪个插件执行，task JSON、状态和退出码都一样。agent 只需要学一次。", code: jsonSnippet },
        { title: "默认安全", description: "key 存在系统钥匙串里，每个 provider 一条。提交请求不会盲目重试。Ctrl-C 不会取消任务。", code: waitSnippet },
      ],
    },
    start: {
      title: "四条命令，从安装到图片",
      description: "添加 provider，保存 key，查看模型支持的参数，然后生成。imgplug 会等待任务完成并保存结果。",
      link: "阅读快速上手",
      file: "快速开始",
      code: `# 安装 provider 插件并保存 key
imgplug provider add vibetoken
imgplug provider login vibetoken

# 查看模型支持哪些参数
imgplug models show vibetoken:bytedance/seedream-5.0-flash

# 生成、等待并保存
imgplug image -m vibetoken:bytedance/seedream-5.0-flash \\
    "a red apple" --aspect 1:1 -o out/`,
    },
    cta: {
      title: "接入你自己的厂商",
      description: "安装 CLI，添加 provider，或者给你正在用的 API 写一个插件。",
      primary: "阅读文档",
      secondary: "编写 provider",
    },
    agentInstall: {
      button: "让 AI agent 安装",
      title: "让 AI agent 安装",
      description: "把这段 prompt 粘贴给你的 AI agent。它会安装 CLI，帮你添加 provider 并登录，然后学会怎么使用。",
      works: "适用于 Claude Code、Codex、Cursor 等能运行命令的 agent。",
      copy: "复制 prompt",
    },
    sponsor: { label: "赞助商", description: "在 iPhone 和 Android 上显示你的 AI 额度" },
    docs: {
      title: "文档",
      onThisPage: "本页内容",
      backToTop: "回到顶部",
      previous: "上一页",
      next: "下一页",
      edit: "在 GitHub 上编辑此页",
      groups: { start: "开始", use: "使用", plugins: "插件", reference: "参考" },
    },
  },
};

export type Copy = (typeof langs)["en"];
