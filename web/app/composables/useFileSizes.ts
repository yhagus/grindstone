/** Writes sizes and shares in the language of the user. */
export function useFileSizes(): {
  /** A number of bytes, such as "1.5 MB". */
  formatSize(bytes: number): string;
  /** A part of the whole, from 0 to 1, such as "45%". */
  formatShare(share: number): string;
} {
  const { locale } = useLocale();

  return {
    formatSize: (bytes) => formatBytes(bytes, locale.value),
    formatShare: (share) => share.toLocaleString(locale.value, { style: "percent" }),
  };
}
