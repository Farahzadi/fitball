import { For } from "solid-js";
import A from "./Link";
import type { JSX } from "@solidjs/web";

export interface TabDefinition {
  href: string;
  label: string;
  shortLabel: string;
  /** Returns a fresh icon element; a JSX node can only be mounted once. */
  icon: (cls: string) => JSX.Element;
  badgeLabel: () => string;
  active: () => boolean;
}

export interface BottomTabBarProps {
  tabs: TabDefinition[];
}

function itemClass(active: boolean): string {
  return [
    "flex min-h-11 flex-col items-center justify-center gap-0.5 border-t-2 px-2 py-1.5 text-xs font-medium transition-colors",
    active
      ? "border-accent-mint text-accent-mint"
      : "border-transparent text-text-secondary hover:text-text-primary",
  ].join(" ");
}

/** Phone-only primary navigation, fixed to the bottom of the viewport. */
export default function BottomTabBar(props: BottomTabBarProps) {
  const gridColsClass = () =>
    props.tabs.length === 4 ? "grid-cols-4" : "grid-cols-3";
  return (
    <nav
      aria-label="Primary navigation"
      class={`bottom-tab-bar no-print fixed inset-x-0 bottom-0 z-40 grid ${gridColsClass()} border-t border-border-subtle bg-surface-card pb-[env(safe-area-inset-bottom)] md:hidden`}
    >
      <For each={props.tabs}>
        {(tab) => (
          <A
            href={tab.href}
            class={itemClass(tab.active())}
            aria-current={tab.active() ? "page" : undefined}
          >
            {tab.icon("h-5 w-5")}
            <span>{tab.shortLabel}</span>
          </A>
        )}
      </For>
    </nav>
  );
}
