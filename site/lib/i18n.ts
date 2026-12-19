// Copy for the home and docs pages in each language.
export type Lang = "en" | "zh";

export const github = "https://github.com/djyde/img-cli";
export const x = "https://x.com/djyde";
export const site = "https://img-cli.dev";

export const installCommands = {
  unix: "curl -fsSL https://img-cli.dev/install.sh | bash",
  windows: "irm https://img-cli.dev/install.ps1 | iex",
  go: "go install github.com/djyde/img-cli/cmd/img-cli@latest",
};

// Real runs of these prompts; the images in public/hero are their outputs.
// The ticks are the lines img-cli prints while it waits.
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

export const langs = {
  en: {
    html: "en",
    home: "/",
    docsBase: "/docs/",
    other: "zh" as Lang,
    otherLabel: "中文",
    meta: {
      title: "img-cli — A universal CLI for image, video, and audio",
      description: "Let your agent generate images, video, and audio with your own API keys, from any AI provider. Works in your terminal and with Claude Code, Codex, and Cursor.",
    },
    nav: { label: "Main", docs: "Docs", plugins: "Providers", blog: "Blog", github: "GitHub", install: "Install" },
    footer: {
      tagline: "One CLI for image, video, and audio.",
      product: "Product",
      docs: "Docs",
      community: "Community",
      links: {
        install: "Install",
        providers: "Providers",
        blog: "Blog",
        llms: "llms.txt",
        quickstart: "Quickstart",
        commands: "Commands",
        agents: "Use with AI agents",
        troubleshooting: "Troubleshooting",
        writing: "Write a provider",
        reference: "Provider reference",
        issues: "Report an issue",
        releases: "Releases",
      },
    },
    hero: {
      // One array item per line; *word* is highlighted.
      title: ["A universal CLI", "for *image*, *video*, and *audio* generation"],
      description: "Let your agent generate images, video, and audio with your own API keys. One CLI, the same commands for every provider.",
      primary: "Get started",
      alts: ["A paper boat on a still lake at dawn", "A ceramic teapot in a sunlit studio", "A neon-lit Tokyo alley in the rain"],
      diagram: { label: "Your agent calls img-cli, which unifies every provider and makes images, video, and audio", providers: "Your API keys", all: "All providers", agent: "Your agent", agents: "Claude Code · Codex · Cursor", outputs: "Results", own: "Add your own provider", image: "Image", video: "Video", audio: "Audio", key: "Your API key" },
    },
    providerGrid: { label: "Official providers" },
    demo: {
      title: "Two ways to use it",
      description: "Ask your AI assistant, or type the command yourself.",
      terminalBody: "Same command for every provider. Files land on disk.",
      chatBody: "Attach a photo and say what you want. Your assistant does the rest.",
      label: "Two ways to use img-cli",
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
    caps: {
      title: "Everything you can make with img-cli",
      description: "Same commands and flags for every provider.",
      docs: "View docs",
      all: "Full CLI reference",
      items: [
        { title: "Text to image", tags: ["Aspect ratio", "Size", "Batch"], code: `img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/`, doc: "images" },
        { title: "Edit with reference images", tags: ["References", "Local files", "URLs"], code: `img-cli image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/`, doc: "images" },
        { title: "Text to video", tags: ["Duration", "Resolution", "Audio"], code: `img-cli video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --audio`, doc: "video" },
        { title: "Frames to video", tags: ["First frame", "Last frame"], code: `img-cli video -m vibetoken:kuaishou/kling-v4-i2v "the flower blooms" --first-frame bud.png --last-frame flower.png`, doc: "video" },
        { title: "Speech", tags: ["Voices", "Speed", "Format"], code: `img-cli speech -m vibetoken:minimax/speech-2.8-hd "Welcome back." --voice English_Graceful_Lady -o hi.mp3`, doc: "speech" },
        { title: "Model discovery", tags: ["List", "Show", "Refresh"], code: `img-cli models show laozhang:MiniMax-H3`, doc: "models" },
      ],
    },
    plugins: {
      title: "Providers are plugins",
      description: "Each provider is one TOML file. No code, no build. Install an official one, or write your own.",
      write: "Write a plugin",
      use: "Using plugins",
      file: "grsai.toml",
    },
    install: {
      title: "Install img-cli",
      description: "One binary for macOS, Windows, and Linux.",
      tabsLabel: "Platform",
      tabs: { unix: "macOS & Linux", windows: "Windows", go: "Go" },
      windowsNote: "Run in PowerShell.",
      docs: "Read the docs",
    },
    providersPage: {
      metaTitle: "Providers · img-cli",
      title: "Providers",
      description: "Each provider connects img-cli to one AI service, with your own API key. The commands are the same for all of them.",
      install: "Install",
      website: "Website",
      key: "API key",
      file: "Source",
      kindLabels: { image: "Image", video: "Video", speech: "Speech", music: "Music" },
      details: {
        vibetoken: { body: "Image, video, and speech models from many labs. Billed in CNY.", kinds: ["image", "video", "speech"] },
        routerbase: { body: "VibeToken outside China. Billed in USD.", kinds: ["image", "video", "speech"] },
        grsai: { body: "Nano Banana and GPT Image, plus Wan, MiniMax H3 and Agnes video. Has a mainland China host.", kinds: ["image", "video"] },
        laozhang: { body: "Nano Banana, GPT Image, FLUX 3, Seedream, and Grok Imagine images, and MiniMax and Muse video, in one account.", kinds: ["image", "video"] },
        aihubmix: { body: "Image and video models from many labs. Billed in USD.", kinds: ["image", "video"] },
        elevenlabs: { body: "Text to speech with your own voices, and music.", kinds: ["speech", "music"] },
        openai: { body: "GPT Image generation and editing, and text to speech.", kinds: ["image", "speech"] },
        google: { body: "Nano Banana images, Gemini Omni Flash video, and Gemini TTS.", kinds: ["image", "video", "speech"] },
        xai: { body: "Grok Imagine images and video, straight from xAI.", kinds: ["image", "video"] },
        recraft: { body: "Design-focused images, including editable SVG vectors.", kinds: ["image"] },
        together: { body: "Open and frontier image, video, and speech models. Billed in USD.", kinds: ["image", "video", "speech"] },
        deepinfra: { body: "Low-cost FLUX and other open image models, and open text to speech.", kinds: ["image", "speech"] },
        replicate: { body: "Official FLUX, Nano Banana, Veo, Kling, Seedance, MiniMax, and Lyria models.", kinds: ["image", "video", "speech", "music"] },
        luma: { body: "Ray 2 video with first and last frames, and Photon images.", kinds: ["video", "image"] },
        openrouter: { body: "One key for Gemini, GPT Image, Seedream, and FLUX images, Veo and Seedance video, and speech.", kinds: ["image", "video", "speech"] },
        fal: { body: "The biggest catalog behind one key: image, video, speech, and music.", kinds: ["image", "video", "speech", "music"] },
        bfl: { body: "FLUX images from FLUX 3.1 to FLUX.2, and FLUX 3 video with audio.", kinds: ["image", "video"] },
        runway: { body: "Gen-4.5 video, Gen-4 images, and dozens of partner models, plus voices and music.", kinds: ["image", "video", "speech", "music"] },
        cartesia: { body: "Fast, natural Sonic voices in 44 languages.", kinds: ["speech"] },
        azure: { body: "GPT Image, OpenAI voices, and Sora 2 on your own Azure resource.", kinds: ["image", "speech", "video"] },
        stability: { body: "Stable Image Ultra, Core, and SD 3.5 images, and Stable Audio music.", kinds: ["image", "music"] },
        ideogram: { body: "Images with crisp text, editing, style references, and transparency.", kinds: ["image"] },
        minimax: { body: "MiniMax H3 and Hailuo video, H3-Image, speech-2.8 voices, and Music 3.0.", kinds: ["image", "video", "speech", "music"] },
        volcengine: { body: "Seedream images, Seedance video up to 4K, and Seed-Audio speech, straight from ByteDance's cloud.", kinds: ["image", "video", "speech"] },
        bailian: { body: "Qwen-Image and Wan images, Wan 3.0 and HappyHorse video, and Qwen speech, straight from Alibaba Cloud.", kinds: ["image", "video", "speech"] },
      } as Record<string, { body: string; kinds: string[] }>,
      write: {
        title: "Write your own provider",
        description: "One TOML file. No code.",
        steps: [
          { title: "Copy the request", body: "Paste the request from the API docs and fill in img-cli's fields." },
          { title: "Point at the result", body: "Say where the task id, status, and files are in the response." },
          { title: "Test and share", body: "Check it with --dry-run, then put it on GitHub as img-cli.toml. Others install it with provider add owner/repo." },
        ],
        guide: "Writing a provider",
        reference: "Provider file reference",
        share: "Add it to the official list",
        shareAnchor: "share-it",
      },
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
    blog: {
      metaTitle: "Blog · img-cli",
      title: "Blog",
      description: "Guides and workflows for generating images, video, and audio in Claude Code, Codex, and Cursor using your own API keys.",
      readMore: "Read guide",
      backToBlog: "All posts",
      onThisPage: "On this page",
      backToTop: "Back to top",
      minRead: "min read",
      relatedPosts: "Related guides",
      ctaTitle: "Ready to connect your agent?",
      ctaBody: "Install img-cli in one command, add any official provider with your own API key, and point your agent or bot at img-cli --help.",
      ctaPrimary: "Read AI agents guide",
      ctaSecondary: "Browse providers",
    },
  },
  zh: {
    html: "zh-CN",
    home: "/zh/",
    docsBase: "/zh/docs/",
    other: "en" as Lang,
    otherLabel: "English",
    meta: {
      title: "img-cli — 图像、视频、音频的通用 CLI",
      description: "让你的 Agent 用你自己的 API Key 生成图像、视频和音频，支持任意 AI provider。终端里直接用，也能让 Claude Code、Codex、Cursor 调用。",
    },
    nav: { label: "主导航", docs: "文档", plugins: "Provider", blog: "博客", github: "GitHub", install: "安装" },
    footer: {
      tagline: "图像、视频、音频的通用 CLI。",
      product: "产品",
      docs: "文档",
      community: "社区",
      links: {
        install: "安装",
        providers: "Provider",
        blog: "博客",
        llms: "llms.txt",
        quickstart: "快速开始",
        commands: "命令",
        agents: "配合 AI Agent 使用",
        troubleshooting: "故障排查",
        writing: "编写 provider",
        reference: "Provider 参考",
        issues: "反馈问题",
        releases: "版本发布",
      },
    },
    hero: {
      title: ["*图像*、*视频*、*音频*生成的", "通用 CLI"],
      description: "让你的 Agent 用你自己的 API Key 生成图像、视频和音频。一个 CLI，所有 Provider 同一套命令。",
      primary: "开始使用",
      alts: ["黎明时静谧湖面上的纸船", "阳光下工作室里的陶瓷茶壶", "雨中霓虹闪烁的东京小巷"],
      diagram: { label: "你的 Agent 调用 img-cli，img-cli 统一所有 Provider，生成图像、视频和音频", providers: "你的 API Key", all: "全部 Provider", agent: "你的 Agent", agents: "Claude Code · Codex · Cursor", outputs: "结果", own: "接入你自己的 Provider", image: "图像", video: "视频", audio: "音频", key: "你的 API Key" },
    },
    providerGrid: { label: "官方 provider" },
    demo: {
      title: "两种使用方式",
      description: "跟 AI 助手说一声，或者自己敲命令。",
      terminalBody: "每家 provider 都是同一条命令，结果直接存到本地。",
      chatBody: "发张图，说你想要什么，剩下的交给助手。",
      label: "使用 img-cli 的两种方式",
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
    caps: {
      title: "用 img-cli 能做什么",
      description: "每家 provider 都用同一套命令和参数。",
      docs: "查看文档",
      all: "查看完整 CLI 文档",
      items: [
        { title: "文生图", tags: ["比例", "尺寸", "批量"], code: `img-cli image -m vibetoken:bytedance/seedream-5.0-flash "a red apple" --aspect 16:9 -o out/`, doc: "images" },
        { title: "参考图编辑", tags: ["参考图", "本地文件", "URL"], code: `img-cli image -m grsai:nano-banana-2.1 "make it watercolor" --ref photo.jpg -o out/`, doc: "images" },
        { title: "文生视频", tags: ["时长", "分辨率", "音频"], code: `img-cli video -m vibetoken:bytedance/seedance-2-t2v "a cat playing piano" --duration 5 --audio`, doc: "video" },
        { title: "首尾帧生视频", tags: ["首帧", "尾帧"], code: `img-cli video -m vibetoken:kuaishou/kling-v4-i2v "the flower blooms" --first-frame bud.png --last-frame flower.png`, doc: "video" },
        { title: "语音合成", tags: ["音色", "语速", "格式"], code: `img-cli speech -m vibetoken:minimax/speech-2.8-hd "欢迎回来。" --voice "Chinese (Mandarin)_News_Anchor" -o hi.mp3`, doc: "speech" },
        { title: "查找模型", tags: ["列表", "详情", "刷新"], code: `img-cli models show laozhang:MiniMax-H3`, doc: "models" },
      ],
    },
    plugins: {
      title: "provider 就是插件",
      description: "每个 provider 就是一个 TOML 文件，不写代码，不用编译。装官方的，或者自己写一个。",
      write: "编写插件",
      use: "插件文档",
      file: "grsai.toml",
    },
    install: {
      title: "安装 img-cli",
      description: "macOS、Windows、Linux 都是一个文件。",
      tabsLabel: "平台",
      tabs: { unix: "macOS 与 Linux", windows: "Windows", go: "Go" },
      windowsNote: "在 PowerShell 中运行。",
      docs: "阅读文档",
    },
    providersPage: {
      metaTitle: "Provider · img-cli",
      title: "Provider",
      description: "每个 provider 接一家 AI 服务，用你自己的 API Key。换哪家，命令都一样。",
      install: "安装",
      website: "官网",
      key: "API key",
      file: "源文件",
      kindLabels: { image: "图像", video: "视频", speech: "语音", music: "音乐" },
      details: {
        vibetoken: { body: "聚合多家图像、视频和语音模型，人民币计费。", kinds: ["image", "video", "speech"] },
        routerbase: { body: "VibeToken 海外版，美元计费。", kinds: ["image", "video", "speech"] },
        grsai: { body: "Nano Banana、GPT Image 图像，以及 Wan、MiniMax H3、Agnes 视频，有国内节点。", kinds: ["image", "video"] },
        laozhang: { body: "一个账号用 Nano Banana、GPT Image、FLUX 3、Seedream、Grok Imagine 生图，以及 MiniMax 和 Muse 视频。", kinds: ["image", "video"] },
        aihubmix: { body: "聚合多家图像和视频模型，美元计费。", kinds: ["image", "video"] },
        elevenlabs: { body: "语音合成，可用自己的音色，还能生成音乐。", kinds: ["speech", "music"] },
        openai: { body: "GPT Image 图像生成与编辑，以及语音合成。", kinds: ["image", "speech"] },
        google: { body: "Nano Banana 图像、Gemini Omni Flash 视频和 Gemini TTS 语音。", kinds: ["image", "video", "speech"] },
        xai: { body: "直连 xAI 的 Grok Imagine 图片与视频。", kinds: ["image", "video"] },
        recraft: { body: "面向设计的图片模型，可生成可编辑的 SVG 矢量图。", kinds: ["image"] },
        together: { body: "开源与前沿的图片、视频和语音模型。按美元计费。", kinds: ["image", "video", "speech"] },
        deepinfra: { body: "低价的 FLUX 等开源图片模型和开源语音合成。", kinds: ["image", "speech"] },
        replicate: { body: "FLUX、Nano Banana、Veo、Kling、Seedance、MiniMax、Lyria 等官方模型。", kinds: ["image", "video", "speech", "music"] },
        luma: { body: "Ray 2 视频（支持首尾帧）与 Photon 图片。", kinds: ["video", "image"] },
        openrouter: { body: "一个密钥用 Gemini、GPT Image、Seedream、FLUX 图片，Veo、Seedance 视频和语音。", kinds: ["image", "video", "speech"] },
        fal: { body: "一个密钥用遍海量模型：图片、视频、语音和音乐。", kinds: ["image", "video", "speech", "music"] },
        bfl: { body: "FLUX 3.1、FLUX.2 等 FLUX 图像，以及带音频的 FLUX 3 视频。", kinds: ["image", "video"] },
        runway: { body: "Gen-4.5 视频、Gen-4 图像和数十个合作模型，还有语音和音乐。", kinds: ["image", "video", "speech", "music"] },
        cartesia: { body: "Sonic 语音合成，快速自然，支持 44 种语言。", kinds: ["speech"] },
        azure: { body: "在你自己的 Azure 资源上使用 GPT Image、OpenAI 语音和 Sora 2。", kinds: ["image", "speech", "video"] },
        stability: { body: "Stable Image Ultra、Core、SD 3.5 图像和 Stable Audio 音乐。", kinds: ["image", "music"] },
        ideogram: { body: "擅长文字渲染的图像，支持编辑、风格参考和透明背景。", kinds: ["image"] },
        minimax: { body: "MiniMax H3 与海螺视频、H3-Image 图像、speech-2.8 语音和 Music 3.0 音乐。", kinds: ["image", "video", "speech", "music"] },
        volcengine: { body: "字节跳动官方的 Seedream 图像、最高 4K 的 Seedance 视频和 Seed-Audio 语音。", kinds: ["image", "video", "speech"] },
        bailian: { body: "阿里云官方的千问 Qwen-Image 与万相图像、万相 3.0 与 HappyHorse 视频和千问语音。", kinds: ["image", "video", "speech"] },
      } as Record<string, { body: string; kinds: string[] }>,
      write: {
        title: "编写自己的 provider",
        description: "一个 TOML 文件，不写代码。",
        steps: [
          { title: "复制请求", body: "把接口文档里的请求贴进来，换成 img-cli 的字段。" },
          { title: "指明结果", body: "写清楚 task id、状态和文件在响应里的位置。" },
          { title: "测试并分享", body: "用 --dry-run 检查，再以 img-cli.toml 放到 GitHub。别人用 provider add owner/repo 就能装。" },
        ],
        guide: "编写 provider",
        reference: "Provider 文件参考",
        share: "加入官方列表",
        shareAnchor: "分享",
      },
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
    blog: {
      metaTitle: "博客 · img-cli",
      title: "博客",
      description: "关于在 Claude Code、Codex、Cursor 等 AI Agent 中使用自己的 API Key 生成图像、视频与音频的实践指南。",
      readMore: "阅读全文",
      backToBlog: "全部文章",
      onThisPage: "本页内容",
      backToTop: "回到顶部",
      minRead: "分钟阅读",
      relatedPosts: "相关指南",
      ctaTitle: "开始让 Agent 和 Bot 生成图片与视频",
      ctaBody: "一条命令安装 img-cli，添加任意官方 provider 并填入自己的 API Key，让你的 Agent 或 Bot 直接通过 img-cli --help 上手调用。",
      ctaPrimary: "查看 AI Agent 指南",
      ctaSecondary: "查看全部 Provider",
    },
  },
};

export type Copy = (typeof langs)["en"];
