import { useLocation, useNavigate } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import {
  draftBadgeLabel,
  drafts,
  newestDraftDate,
  playerBadgeLabel,
} from "../api/store";

interface LinkProps {
  href: string;
  class?: string;
  children: JSX.Element;
}

function A(props: LinkProps) {
  const navigate = useNavigate();
  return (
    <a
      href={props.href}
      class={props.class}
      onClick={(event) => {
        if (
          event.button !== 0 ||
          event.metaKey ||
          event.ctrlKey ||
          event.shiftKey ||
          event.altKey
        ) {
          return;
        }
        event.preventDefault();
        navigate(props.href);
      }}
    >
      {props.children}
    </a>
  );
}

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

const playersIcon = (
  <svg
    aria-hidden="true"
    viewBox="0 0 20 20"
    class="h-4 w-4"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
  >
    <circle cx="7.25" cy="6.75" r="2.9" />
    <path
      d="M1.5 16.5c.7-2.7 2.9-4.4 5.75-4.4s5.05 1.7 5.75 4.4"
      stroke-linecap="round"
    />
    <circle cx="14.25" cy="7.75" r="2.1" />
    <path d="M14.6 12.5c2.1.35 3.6 1.95 4.1 4.4" stroke-linecap="round" />
  </svg>
);

const builderIcon = (
  <svg
    aria-hidden="true"
    viewBox="0 0 20 20"
    class="h-4 w-4"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
  >
    <path
      d="M11 1.5 4 11.5h4.5L9 18.5l7-10h-4.5L11 1.5Z"
      stroke-linejoin="round"
    />
  </svg>
);

const historyIcon = (
  <svg
    aria-hidden="true"
    viewBox="0 0 20 20"
    class="h-4 w-4"
    fill="none"
    stroke="currentColor"
    stroke-width="1.6"
  >
    <circle cx="10" cy="10" r="7.4" />
    <path d="M10 5.6V10l3 2.1" stroke-linecap="round" stroke-linejoin="round" />
  </svg>
);

interface TabProps {
  href: string;
  label: string;
  icon: JSX.Element;
  badgeLabel: () => string;
  active: boolean;
}

function Tab(props: TabProps) {
  return (
    <A href={props.href} class={tabClass(props.active)}>
      {props.icon}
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
  const playerPoolActive = location.pathname === "/";
  const builderActive = location.pathname === "/generate";
  const historyActive =
    location.pathname === "/history" || location.pathname.startsWith("/drafts/");

  return (
    <div class="min-h-screen bg-surface-base">
      <header class="no-print border-b border-border-subtle">
        <div class="mx-auto flex max-w-[80rem] flex-wrap items-center justify-between gap-3 px-6 py-3">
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
          <div class="flex flex-wrap items-center gap-2">
            <span class="pill">Feature branch: 002-screenshot-ui-redesign</span>
            <span class="pill">{draftStatusLabel()}</span>
            <span class="pill">Single Organizer (No Login Required)</span>
          </div>
        </div>
      </header>
      <nav aria-label="Primary navigation" class="no-print border-b border-border-subtle">
        <div class="mx-auto flex max-w-[80rem] px-6">
          <Tab
            href="/"
            label="Player Pool"
            icon={playersIcon}
            badgeLabel={playerBadgeLabel}
            active={playerPoolActive}
          />
          <Tab
            href="/generate"
            label="Draft Builder"
            icon={builderIcon}
            badgeLabel={playerBadgeLabel}
            active={builderActive}
          />
          <Tab
            href="/history"
            label="Draft History"
            icon={historyIcon}
            badgeLabel={draftBadgeLabel}
            active={historyActive}
          />
        </div>
      </nav>
      <main class="mx-auto max-w-[80rem] px-6 py-6">{props.children}</main>
    </div>
  );
}
