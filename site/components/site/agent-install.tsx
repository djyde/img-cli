"use client";

// A hero button that opens a prompt to copy into an AI agent, which then
// installs and sets up the CLI on its own.
import { Bot } from "lucide-react";
import { CopyButton } from "@/components/arc/copy-button/copy-button";
import { Dialog, DialogContent, DialogTrigger } from "@/components/arc/dialog/dialog";
import type { Copy } from "@/lib/i18n";
import styles from "./home.module.css";

export function AgentInstall({ copy, prompt }: { copy: Copy["agentInstall"]; prompt: string }) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <button type="button" className={styles.agentButton}>
          <Bot size={16} strokeWidth={1.75} aria-hidden="true" />
          {copy.button}
        </button>
      </DialogTrigger>
      <DialogContent title={copy.title} description={copy.description} className={styles.agentDialog}>
        <pre className={styles.agentPrompt} tabIndex={0} aria-label={copy.title}>
          {prompt}
        </pre>
        <div className={styles.agentFooter}>
          <span>{copy.works}</span>
          <CopyButton value={prompt} label={copy.copy} />
        </div>
      </DialogContent>
    </Dialog>
  );
}
