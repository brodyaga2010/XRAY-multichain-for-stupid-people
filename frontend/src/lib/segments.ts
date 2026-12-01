/**
 * Ширина сегмента SegmentedControl из Glisse: сегменты там одинаковые (по умолчанию 84px),
 * поэтому ширину берём по самой длинной подписи. Подпись без текста (значок) — узкий сегмент.
 * compact — мелкий шрифт (12px) и узкие поля: для переключателей внутри небольших блоков.
 */
const regular = { charPx: 7.4, paddingPx: 26, iconPx: 44, minTextPx: 64 }; // Geist 13px
const compactSize = { charPx: 6.6, paddingPx: 18, iconPx: 36, minTextPx: 48 }; // Geist 12px

export function segmentWidth(options: Array<{ text?: string; count?: number }>, compact = false) {
  const size = compact ? compactSize : regular;
  let widest = 0;
  for (const option of options) {
    const text = option.text ?? "";
    if (!text) {
      widest = Math.max(widest, size.iconPx);
      continue;
    }
    const chars = text.length + (option.count !== undefined ? String(option.count).length + 1 : 0);
    widest = Math.max(widest, Math.ceil(chars * size.charPx + size.paddingPx), size.minTextPx);
  }
  return widest || size.iconPx;
}

/** Ширина сегмента, когда переключатель растянут на всю ширину блока: поровну, но не уже подписей. */
export function fillSegmentWidth(containerPx: number, count: number, minPx: number) {
  if (count <= 0 || containerPx <= 0) return minPx;
  return Math.max(minPx, Math.floor(containerPx / count));
}
