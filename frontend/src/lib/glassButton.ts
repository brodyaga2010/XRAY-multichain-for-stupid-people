/** Как кнопка кабинета (shadcn) становится кнопкой Glisse в оформлении «Стекло». */

type ButtonVariant = "default" | "outline" | "secondary" | "ghost" | "destructive" | "link" | null | undefined;
type ButtonSize =
  | "default"
  | "xs"
  | "sm"
  | "lg"
  | "icon"
  | "icon-xs"
  | "icon-sm"
  | "icon-lg"
  | null
  | undefined;

export interface GlassButtonLook {
  variant: "glass" | "filled";
  destructive: boolean;
  size: "sm" | "md" | "lg";
  /** Кнопка-значок: круглая, без подписи. */
  iconOnly: boolean;
}

/** Основная кнопка — залитая акцентом, остальные — стекло; «destructive» — красная. */
export function glassButtonLook(variant: ButtonVariant, size: ButtonSize): GlassButtonLook {
  const iconOnly = typeof size === "string" && size.startsWith("icon");
  const small = size === "xs" || size === "sm" || size === "icon-xs" || size === "icon-sm";
  return {
    variant: (variant ?? "default") === "default" ? "filled" : "glass",
    destructive: variant === "destructive",
    size: small ? "sm" : "md",
    iconOnly
  };
}

/**
 * Классы, которые остаются кнопке Glisse: раскладка, положение и видимость (ширина, отступы, flex, absolute, скрытие).
 * Цвета, высоты, рамки и скругления отбрасываются — их задаёт стекло.
 */
const keepPrefixes = [
  "w-",
  "min-w-",
  "max-w-",
  "flex-",
  "grow",
  "shrink",
  "basis-",
  "self-",
  "justify-self-",
  "col-",
  "row-",
  "order-",
  "m-",
  "mx-",
  "my-",
  "mt-",
  "mb-",
  "ml-",
  "mr-",
  "ms-",
  "me-",
  "absolute",
  "relative",
  "fixed",
  "sticky",
  "top-",
  "right-",
  "bottom-",
  "left-",
  "inset-",
  "z-",
  "hidden",
  "block",
  "inline-flex",
  "flex",
  "sr-only"
];

export function glassLayoutClasses(className: string | undefined) {
  if (!className) return undefined;
  const kept = className
    .split(/\s+/)
    .filter(Boolean)
    .filter((token) => {
      const base = token.slice(token.lastIndexOf(":") + 1).replace(/^!/, "");
      return keepPrefixes.some((prefix) => base === prefix || base.startsWith(prefix));
    });
  return kept.length > 0 ? kept.join(" ") : undefined;
}
