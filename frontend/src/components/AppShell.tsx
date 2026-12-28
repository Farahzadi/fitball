import { useLocation } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import { attendanceBadgeLabel } from "../api/attendance";
import { authRestricted, canManage } from "../api/auth";
import {
  draftBadgeLabel,
  drafts,
  newestDraftDate,
  playerBadgeLabel,
} from "../api/store";
import A from "./Link";
import BottomTabBar from "./BottomTabBar";
import type { TabDefinition } from "./BottomTabBar";
import { For, createSignal } from "solid-js";

function formatUtcDate(iso: string): string {
  const date = new Date(iso);
  const year = date.getUTCFullYear();
  const month = String(date.getUTCMonth() + 1).padStart(2, "0");
  const day = String(date.getUTCDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function draftStatusLabel(): string {
  const date = newestDraftDate();
  if (date !== null) {
    return `DRAFT: ${formatUtcDate(date)}`;
  }
  if (drafts() !== null) {
    return "DRAFT: No saved drafts";
  }
  return "DRAFT: —";
}

function tabClass(active: boolean): string {
  return [
    "flex items-center gap-1.5 border-b-2 px-4 py-3 text-sm font-medium transition-colors",
    active
      ? "border-accent-mint text-accent-mint"
      : "border-transparent text-text-secondary hover:text-text-primary",
  ].join(" ");
}

function badgeClass(): string {
  return "ml-1 rounded-full bg-accent-soft px-2 py-0.5 text-xs leading-4 text-accent-soft-text";
}

const iconProps = {
  "aria-hidden": "true" as const,
  viewBox: "0 0 20 20",
  fill: "none",
  stroke: "currentColor",
  "stroke-width": "1.6",
};

// Functions, not constants: a Solid JSX node mounts in one place only, and
// both the top nav and the bottom tab bar render these icons.
const playersIcon = (cls: string) => (
  <svg {...iconProps} class={cls}>
    <circle cx="7.25" cy="6.75" r="2.9" />
    <path
      d="M1.5 16.5c.7-2.7 2.9-4.4 5.75-4.4s5.05 1.7 5.75 4.4"
      stroke-linecap="round"
    />
    <circle cx="14.25" cy="7.75" r="2.1" />
    <path d="M14.6 12.5c2.1.35 3.6 1.95 4.1 4.4" stroke-linecap="round" />
  </svg>
);

const builderIcon = (cls: string) => (
  <svg {...iconProps} class={cls}>
    <path
      d="M11 1.5 4 11.5h4.5L9 18.5l7-10h-4.5L11 1.5Z"
      stroke-linejoin="round"
    />
  </svg>
);

const historyIcon = (cls: string) => (
  <svg {...iconProps} class={cls}>
    <circle cx="10" cy="10" r="7.4" />
    <path d="M10 5.6V10l3 2.1" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
);

const attendanceIcon = (cls: string) => (
  <svg {...iconProps} class={cls}>
    <rect x="3.5" y="3" width="13" height="14.5" rx="2" />
    <path d="M7 10.5 9.2 12.7 13.5 8" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
);

function Tab(props: TabDefinition) {
  return (
    <A href={props.href} class={tabClass(props.active())}>
      {props.icon("h-4 w-4")}
      <span>{props.label}</span>
      <span class={badgeClass()}>{props.badgeLabel()}</span>
    </A>
  );
}

interface AppShellProps {
  children?: JSX.Element;
}

export default function AppShell(props: AppShellProps) {
  const location = useLocation();
  const playerPoolActive = () => location.pathname === "/";
  const attendanceActive = () => location.pathname === "/attendance";
  const builderActive = () => location.pathname === "/generate";
  const historyActive = () =>
    location.pathname === "/history" || location.pathname.startsWith("/drafts/");

  const [pillsOpen, setPillsOpen] = createSignal(false);

  const accessPillLabel = () => {
    if (!authRestricted()) {
      return "Single Organizer (No Login Required)";
    }
    return canManage() ? "Admin Access" : "Read-Only Viewer";
  };

  const tabs: TabDefinition[] = [
    {
      href: "/",
      label: "Player Pool",
      shortLabel: "Players",
      icon: playersIcon,
      badgeLabel: playerBadgeLabel,
      active: playerPoolActive,
    },
    {
      href: "/attendance",
      label: "Attendance",
      shortLabel: "Attend",
      icon: attendanceIcon,
      badgeLabel: attendanceBadgeLabel,
      active: attendanceActive,
    },
    {
      href: "/generate",
      label: "Draft Builder",
      shortLabel: "Builder",
      icon: builderIcon,
      badgeLabel: playerBadgeLabel,
      active: builderActive,
    },
    {
      href: "/history",
      label: "Draft History",
      shortLabel: "History",
      icon: historyIcon,
      badgeLabel: draftBadgeLabel,
      active: historyActive,
    },
  ];

  return (
    <div class="min-h-screen bg-surface-base">
      <header class="no-print border-b border-border-subtle">
        <div class="mx-auto flex max-w-[80rem] flex-wrap items-center justify-between gap-3 px-4 py-2 md:px-6 md:py-3">
          <div class="flex items-center gap-2.5">
            <svg
              aria-hidden="true"
              viewBox="0 0 32 32"
              class="h-7 w-7 shrink-0 fill-accent-mint"
            >
              <path
                fill-rule="evenodd"
                d="M16 3 28.36 11.98 23.64 26.52 8.36 26.52 3.64 11.98 16 3Zm0 6.2a6.8 6.8 0 1 0 0 13.6 6.8 6.8 0 0 0 0-13.6Z"
              />
            </svg>
            <span class="font-bold tracking-wide text-text-primary">
              PITCHDRAFT
            </span>
          </div>
          <button
            type="button"
            class="tap-icon no-print rounded-full text-text-secondary hover:text-text-primary md:hidden"
            aria-label="Show status details"
            aria-expanded={pillsOpen() ? "true" : "false"}
            aria-controls="status-pills"
            onClick={() => setPillsOpen((open) => !open)}
          >
            <svg
              aria-hidden="true"
              viewBox="0 0 20 20"
              class="h-5 w-5"
              fill="none"
              stroke="currentColor"
              stroke-width="1.6"
            >
              <circle cx="10" cy="10" r="7.4" />
              <path d="M10 9v5" stroke-linecap="round" />
              <circle cx="10" cy="6.3" r="0.6" fill="currentColor" />
            </svg>
          </button>
          <div
            id="status-pills"
            class={
              pillsOpen()
                ? "flex w-full flex-wrap items-center gap-2 md:w-auto"
                : "hidden flex-wrap items-center gap-2 md:flex"
            }
          >
            <span class="pill">Feature branch: 002-screenshot-ui-redesign</span>
            <span class="pill">{draftStatusLabel()}</span>
            <span class="pill">{accessPillLabel()}</span>
          </div>
        </div>
      </header>
      <nav
        aria-label="Primary navigation"
        class="no-print hidden border-b border-border-subtle md:block"
      >
        <div class="mx-auto flex max-w-[80rem] px-6">
          <For each={tabs}>{(tab) => <Tab {...tab} />}</For>
        </div>
      </nav>
      <main class="mx-auto max-w-[80rem] px-4 py-4 pb-[calc(4rem+env(safe-area-inset-bottom))] md:px-6 md:py-6">
        {props.children}
      </main>
      <BottomTabBar tabs={tabs} />
    </div>
  );
}
