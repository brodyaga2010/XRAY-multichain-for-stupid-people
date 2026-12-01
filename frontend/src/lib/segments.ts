/**
 * Ширина сегмента SegmentedControl из Glisse: сегменты там одинаковые (по умолчанию 84px),
 * поэтому ширину берём по самой длинной подписи. Подпись без текста (значок) — узкий сегмент.
 */
const CHAR_PX = 7.4; // средняя ширина символа Geist 13px
const PADDING_PX = 26;
const ICON_PX = 44;
const MIN_TEXT_PX = 64;

export function segmentWidth(options: Array<{ text?: string; count?: number }>) {
  let widest = 0;
  for (const option of options) {
    const text = option.text ?? "";
    if (!text) {
      widest = Math.max(widest, ICON_PX);
      continue;
    }
    const chars = text.length + (option.count !== undefined ? String(option.count).length + 1 : 0);
    widest = Math.max(widest, Math.ceil(chars * CHAR_PX + PADDING_PX), MIN_TEXT_PX);
  }
  return widest || ICON_PX;
}
