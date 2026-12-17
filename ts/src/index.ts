import { button, el, render } from "@krewire/ui";
import { toCssVars } from "@krewire/ui-styles";

export function renderCard(title: string): string {
  return render(el("section", { class: "kui-card" }, el("h2", {}, title), button("Open")));
}

export function renderThemeCss(): string {
  return toCssVars();
}
