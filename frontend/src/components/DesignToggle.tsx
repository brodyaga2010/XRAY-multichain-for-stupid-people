import { FilterChips } from "@/components/FilterChips";
import { Design, useDesign } from "@/lib/design";

export const designOptions: Array<{ id: Design; label: string }> = [
  { id: "glass", label: "Стекло" },
  { id: "classic", label: "Классика" }
];

/** Оформление кабинета: Liquid Glass или прежний вид. */
export function DesignToggle() {
  const [design, setDesign] = useDesign();
  return <FilterChips<Design> label="Оформление" className="w-auto" value={design} onChange={setDesign} options={designOptions} />;
}
