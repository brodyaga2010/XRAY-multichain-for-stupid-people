import { Monitor, Moon, Sun } from "lucide-react";
import { FilterChips } from "@/components/FilterChips";
import { ThemeChoice, useTheme } from "@/lib/theme";

/** Переключатель темы сегментами — для страницы профиля. */
export function ThemeToggleInline() {
  const [choice, setChoice] = useTheme();
  return (
    <FilterChips<ThemeChoice>
      label="Тема"
      className="w-auto"
      value={choice}
      onChange={setChoice}
      options={[
        { id: "light", label: <Sun className="size-4" />, title: "Светлая" },
        { id: "dark", label: <Moon className="size-4" />, title: "Тёмная" },
        { id: "system", label: <Monitor className="size-4" />, title: "Как в системе" }
      ]}
    />
  );
}
