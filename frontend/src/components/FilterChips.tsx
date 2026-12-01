import { SegmentedControl } from "glisse";
import type { CSSProperties, ReactNode } from "react";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useGlass } from "@/lib/design";
import { segmentWidth } from "@/lib/segments";
import { cn } from "@/lib/utils";

/** Переключатель фильтра (сегменты). В «Стекле» — SegmentedControl из Glisse с линзой на выбранном. */
export function FilterChips<T extends string>({
  options,
  value,
  onChange,
  label,
  compact = false,
  className
}: {
  /** count — сколько записей в этой группе, показывается рядом с названием. */
  options: Array<{ id: T; label: ReactNode; count?: number; title?: string }>;
  value: T;
  onChange: (value: T) => void;
  label?: string;
  /** Мелкий шрифт и растяжка на всю ширину — для узких колонок. */
  compact?: boolean;
  className?: string;
}) {
  const glass = useGlass();

  if (glass) {
    return (
      <div className={cn("min-w-0 scrollbar-none overflow-x-auto", className)}>
        <SegmentedControl
          aria-label={label ?? "Выбор"}
          // не сжимается под ширину строки: сегменты Glisse равной ширины, иначе длинные подписи наезжают
          className="shrink-0"
          style={
            {
              "--lg-tab-width": `${segmentWidth(
                options.map((item) => ({ text: typeof item.label === "string" ? item.label : undefined, count: item.count }))
              )}px`
            } as CSSProperties
          }
          size="sm"
          value={value}
          onValueChange={(next) => onChange(next as T)}
          items={options.map((item) => ({
            value: item.id,
            label: (
              <span className="inline-flex items-center gap-1 whitespace-nowrap" title={item.title}>
                {item.label}
                {item.count !== undefined && <span className="tabular-nums opacity-55">{item.count}</span>}
              </span>
            )
          }))}
        />
      </div>
    );
  }

  return (
    <Tabs value={value} onValueChange={(next) => onChange(next as T)} className={cn("min-w-0", className)}>
      <TabsList aria-label={label} className={cn("w-full max-w-full justify-start scrollbar-none overflow-x-auto", !compact && "sm:w-fit")}>
        {options.map((item) => (
          <TabsTrigger
            key={item.id}
            value={item.id}
            title={item.title}
            aria-label={item.title}
            className={compact ? "px-1 text-xs" : "gap-1 px-0.5 text-xs sm:gap-1.5 sm:px-3 sm:text-sm"}
          >
            {item.label}
            {item.count !== undefined && (
              <span className="tabular-nums opacity-55">{item.count}</span>
            )}
          </TabsTrigger>
        ))}
      </TabsList>
    </Tabs>
  );
}
