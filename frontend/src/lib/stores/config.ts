import { writable } from "svelte/store";

export const autoHide = writable<boolean>(true);
export const soundFeedback = writable<boolean>(true);
export const startAtLogin = writable<boolean>(false);
export const hotkeyVK = writable<number>(0xa3);

// Audio preprocessing
export const enableVAD = writable<boolean>(true);
export const enableNormalize = writable<boolean>(true);
export const enablePreBuffer = writable<boolean>(true);

// ASR engine
export const asrEngine = writable<string>("local");
export const asrModel = writable<string>("");

// LLM correction
export interface CorrectionConfig {
  enabled: boolean;
  provider: string;
  endpoint: string;
  apiKey: string;
  model: string;
  timeoutMs: number;
  enableThinking: boolean;
  providerApiKeys?: Record<string, string>;
}

export const correctionConfig = writable<CorrectionConfig>({
  enabled: false,
  provider: "vllm",
  endpoint: "",
  apiKey: "",
  model: "",
  timeoutMs: 3000,
  enableThinking: false,
});
