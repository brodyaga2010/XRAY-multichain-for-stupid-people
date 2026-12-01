import { SegmentedControl } from "glisse";
import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from "react";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useGlass } from "@/lib/design";
import { fillSegmentWidth, segmentWidth } from "@/lib/segments";
import { cn } from "@/lib/utils";

/** Переключатель фильтра (сегменты). В «Стекле» — SegmentedControl из Glisse с линзой на выбранном. */
export function FilterChips<T extends string>({
  options,
  value,
  onChange,
  label,
  compact = false,
  fill = false,
  className
}: {
  /** count — сколько записей в этой группе, показывается рядом с названием. */
  options: Array<{ id: T; label: ReactNode; count?: number; title?: string }>;
  value: T;
  onChange: (value: T) => void;
  label?: string;
  /** Мелкий шрифт (в «Классике» ещё и растяжка на всю ширину) — для небольших блоков и узких колонок. */
  compact?: boolean;
  /** На всю ширину блока, сегменты поровну. */
  fill?: boolean;
  className?: string;
}) {
  const glass = useGlass();
  // Сегменты Glisse одной ширины (--lg-tab-width): чтобы растянуть на весь блок, делим его ширину сами.
  const wrapRef = useRef<HTMLDivElement>(null);
  const [wrapWidth, setWrapWidth] = useState(0);
  useEffect(() => {
    const node = wrapRef.current;
    if (!glass || !fill || !node) return;
    const observer = new ResizeObserver(([entry]) => setWrapWidth(entry.contentRect.width));
    observer.observe(node);
    return () => observer.disconnect();
  }, [glass, fill]);

  if (glass) {
    const labelWidth = segmentWidth(
      options.map((item) => ({ text: typeof item.label === "string" ? item.label : undefined, count: item.count })),
      compact
    );
    const tabWidth = fill ? fillSegmentWidth(wrapWidth, options.length, labelWidth) : labelWidth;
    return (
      // Прокрутка на узком экране обрезала бы линзу, которая при нажатии выходит за край сегментов:
      // даём ей место полями и гасим их отрицательными отступами — раскладка вокруг не меняется.
      <div ref={wrapRef} className={cn("-m-3 min-w-0 scrollbar-none overflow-x-auto p-3", className)}>
        <SegmentedControl
          aria-label={label ?? "Выбор"}
          // не сжимается под ширину строки: сегменты Glisse равной ширины, иначе длинные подписи наезжают
          className="shrink-0"
          size={compact ? "sm" : undefined}
          style={{ "--lg-tab-width": `${tabWidth}px` } as CSSProperties}
          value={value}
          onValueChange={(next) => onChange(next as T)}
          items={options.map((item) => ({
            value: item.id,
            label: (
              // flex, а не inline-flex: иначе значок садится на базовую линию текста Glisse и уезжает вверх
              <span
                className={cn("flex items-center justify-center gap-1 whitespace-nowrap", compact && "text-xs")}
                title={item.title}
              >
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
      <TabsList aria-label={label} className={cn("w-full max-w-full justify-start scrollbar-none overflow-x-auto", !compact && !fill && "sm:w-fit")}>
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
