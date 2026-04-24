import { writable, derived } from "svelte/store";
import zh from "./zh.json";
import en from "./en.json";

export type Locale = "zh" | "en";

const translations: Record<Locale, Record<string, any>> = { zh, en };

const STORAGE_KEY = "voicemore-locale";

function detectLocale(): Locale {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === "zh" || saved === "en") return saved;
  } catch {}
  return "zh";
}

export const locale = writable<Locale>(detectLocale());

locale.subscribe((l) => {
  try {
    localStorage.setItem(STORAGE_KEY, l);
  } catch {}
});

function translate(
  loc: Locale,
  key: string,
  params?: Record<string, string>
): string {
  const parts = key.split(".");
  let value: any = translations[loc];

  for (const part of parts) {
    if (value == null) return key;
    value = value[part];
  }

  if (typeof value !== "string") return key;

  if (params) {
    for (const [k, v] of Object.entries(params)) {
      value = value.replace(`{${k}}`, v);
    }
  }

  return value;
}

export const t = derived(locale, ($locale) => {
  return (key: string, params?: Record<string, string>): string => {
    return translate($locale, key, params);
  };
});

export function setLocale(l: Locale) {
  locale.set(l);
}
