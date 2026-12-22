import { For, Show, createEffect, createSignal, untrack } from "solid-js";
import { ApiClientError, createPlayer, updatePlayer } from "../api/client";
import { refreshPlayers } from "../api/store";
import { ATTRIBUTE_META, overallFromAttributes } from "../presentation/players";
import type { AttributesKey } from "../presentation/players";
import type { Attributes, Player, PlayerInput } from "../types";

const ATTRIBUTE_ERROR_TEXT = "Value must be an integer between 1 and 10";
const NAME_ERROR_TEXT = "Player name is required.";
const VALIDITY_LINE = "✓ Valid rating range (all attributes 1–10)";
const SUSPENDED_SCORE_TEXT = "Calculation suspended due to invalid attribute";
const EDIT_WARNING_TEXT =
  "Modifying this player will not affect past saved drafts in History.";

type RawValues = Record<AttributesKey, string>;
type ServerErrors = Partial<Record<AttributesKey, string>>;
type ParsedAttribute = { valid: true; value: number } | { valid: false };

export interface PlayerDrawerProps {
  mode: "create" | "edit";
  player?: Player | null;
  onClose: () => void;
}

function parseAttributeValue(raw: string): ParsedAttribute {
  const trimmed = raw.trim();
  if (trimmed === "") {
    return { valid: false };
  }
  const value = Number(trimmed);
  if (
    !Number.isFinite(value) ||
    !Number.isInteger(value) ||
    value < 1 ||
    value > 10
  ) {
    return { valid: false };
  }
  return { valid: true, value };
}

/** Keeps the slider usable while the editable value is temporarily invalid. */
function sliderDisplay(raw: string): string {
  const value = Number(raw);
  if (!Number.isFinite(value)) {
    return "5";
  }
  return String(Math.min(10, Math.max(1, Math.round(value))));
}

function formulaText(attributes: Attributes): string {
  const terms = ATTRIBUTE_META.map(
    (meta) => `${attributes[meta.key]}×${meta.weight}`,
  );
  return `${terms.join(" + ")} ÷ 24`;
}

function rawValuesFor(resolve: (key: AttributesKey) => number): RawValues {
  const values = {} as RawValues;
  for (const meta of ATTRIBUTE_META) {
    values[meta.key] = String(resolve(meta.key));
  }
  return values;
}

export default function PlayerDrawer(props: PlayerDrawerProps) {
  const mode = untrack(() => props.mode);
  const initialPlayer = untrack(() => props.player ?? null);

  const [name, setName] = createSignal(initialPlayer?.name ?? "");
  const [nameTouched, setNameTouched] = createSignal(false);
  const [rawValues, setRawValues] = createSignal<RawValues>(
    initialPlayer === null
      ? rawValuesFor(() => 5)
      : rawValuesFor((key) => initialPlayer.attributes[key]),
  );
  const [serverErrors, setServerErrors] = createSignal<ServerErrors>({});
  const [globalError, setGlobalError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);

  let panelRef: HTMLElement | undefined;
  let nameInputRef: HTMLInputElement | undefined;

  const fieldInvalid = (key: AttributesKey): boolean =>
    parseAttributeValue(rawValues()[key]).valid === false ||
    serverErrors()[key] !== undefined;

  const allAttributesValid = (): boolean =>
    ATTRIBUTE_META.every((meta) => !fieldInvalid(meta.key));

  const invalidAttributes = () =>
    ATTRIBUTE_META.filter((meta) => fieldInvalid(meta.key));

  const nameError = (): string | null =>
    name().trim() === "" && nameTouched() ? NAME_ERROR_TEXT : null;

  const submitDisabled = (): boolean =>
    name().trim() === "" || !allAttributesValid() || saving();

  const validAttributes = (): Attributes | null => {
    const attributes = {} as Record<AttributesKey, number>;
    for (const meta of ATTRIBUTE_META) {
      const parsed = parseAttributeValue(rawValues()[meta.key]);
      if (!parsed.valid) {
        return null;
      }
      attributes[meta.key] = parsed.value;
    }
    return attributes as Attributes;
  };

  const score = (): { overall: number; formula: string } | null => {
    const attributes = validAttributes();
    if (attributes === null) {
      return null;
    }
    return {
      overall: overallFromAttributes(attributes),
      formula: formulaText(attributes),
    };
  };

  const updateRaw = (key: AttributesKey, raw: string): void => {
    setRawValues((current) => ({ ...current, [key]: raw }));
    setServerErrors((current) => {
      if (current[key] === undefined) {
        return current;
      }
      const next = { ...current };
      delete next[key];
      return next;
    });
  };

  const submit = async (event: Event): Promise<void> => {
    event.preventDefault();
    if (saving()) {
      return;
    }
    const trimmedName = name().trim();
    const attributes = validAttributes();
    if (trimmedName === "" || attributes === null) {
      return;
    }
    setGlobalError(null);
    setServerErrors({});
    setSaving(true);
    try {
      const input: PlayerInput = { name: trimmedName, attributes };
      if (mode === "edit" && initialPlayer !== null) {
        await updatePlayer(initialPlayer.id, input);
      } else {
        await createPlayer(input);
      }
      await refreshPlayers();
      props.onClose();
    } catch (error) {
      if (error instanceof ApiClientError) {
        const mapped: ServerErrors = {};
        for (const meta of ATTRIBUTE_META) {
          if (error.fieldErrors[`attributes.${meta.key}`] !== undefined) {
            mapped[meta.key] = ATTRIBUTE_ERROR_TEXT;
          }
        }
        if (Object.keys(mapped).length > 0) {
          setServerErrors(mapped);
        } else {
          setGlobalError(error.globalMessage ?? error.message);
        }
      } else {
        setGlobalError("Unable to save player. Please try again.");
      }
    } finally {
      setSaving(false);
    }
  };

  const handleKeyDown = (event: KeyboardEvent): void => {
    if (event.key === "Escape") {
      event.preventDefault();
      props.onClose();
      return;
    }
    if (event.key !== "Tab" || panelRef === undefined) {
      return;
    }
    const focusables = Array.from(
      panelRef.querySelectorAll<HTMLElement>(
        'button:not([disabled]), input:not([disabled]), select, textarea, [tabindex]:not([tabindex="-1"])',
      ),
    );
    if (focusables.length === 0) {
      return;
    }
    const first = focusables[0]!;
    const last = focusables[focusables.length - 1]!;
    const active = document.activeElement;
    const inside = active !== null && panelRef.contains(active);
    if (event.shiftKey && (!inside || active === first)) {
      event.preventDefault();
      last.focus();
    } else if (!event.shiftKey && (!inside || active === last)) {
      event.preventDefault();
      first.focus();
    }
  };

  createEffect(
    () => true,
    () => {
      const previousFocus =
        document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null;
      const previousOverflow = document.body.style.overflow;
      document.body.style.overflow = "hidden";
      nameInputRef?.focus();
      return () => {
        document.body.style.overflow = previousOverflow;
        previousFocus?.focus();
      };
    },
  );

  return (
    <div
      class="no-print fixed inset-0 z-50"
      role="dialog"
      aria-modal="true"
      aria-labelledby="player-drawer-title"
      onKeyDown={handleKeyDown}
    >
      <div
        class="absolute inset-0 bg-black/50"
        aria-hidden="true"
        onClick={() => props.onClose()}
      />
      <aside
        ref={panelRef}
        class="absolute right-0 top-0 h-dvh w-[28rem] max-w-full overflow-y-auto border-l border-border-subtle bg-surface-card"
      >
        <header class="sticky top-0 z-10 flex items-center justify-between gap-4 border-b border-border-subtle bg-surface-card p-4">
          <h2 id="player-drawer-title" class="text-lg font-semibold text-text-primary">
            {mode === "edit" ? "Edit Player" : "Create Player"}
          </h2>
          <button
            type="button"
            aria-label="Close"
            class="tap-icon text-text-secondary hover:text-text-primary"
            onClick={() => props.onClose()}
          >
            ×
          </button>
        </header>

        <Show when={mode === "edit"}>
          <p class="bg-warning-bg px-4 py-2 text-sm text-warning-text">
            {EDIT_WARNING_TEXT}
          </p>
        </Show>

        <form class="flex flex-col gap-4 p-4" onSubmit={submit} novalidate>
          <div class="flex flex-col gap-1">
            <label for="player-drawer-name" class="text-sm text-text-secondary">
              Player Name
            </label>
            <input
              id="player-drawer-name"
              ref={nameInputRef}
              type="text"
              required
              value={name()}
              onInput={(event) => {
                setNameTouched(true);
                setName(event.currentTarget.value);
              }}
              aria-invalid={nameError() === null ? "false" : "true"}
              aria-describedby={
                nameError() === null ? undefined : "player-drawer-name-error"
              }
              class="scroll-mb-24 rounded border border-border-subtle bg-surface-inset px-2 py-1 text-text-primary"
            />
            <Show when={nameError()}>
              {(message) => (
                <p id="player-drawer-name-error" class="text-sm text-rating-danger">
                  {message()}
                </p>
              )}
            </Show>
          </div>

          <For each={ATTRIBUTE_META}>
            {(meta) => {
              const sliderId = `player-drawer-${meta.key}`;
              const valueId = `${sliderId}-value`;
              const errorId = `${sliderId}-error`;
              return (
                <div class="flex flex-col gap-1">
                  <div class="flex items-center justify-between">
                    <label for={sliderId} class="text-sm text-text-secondary">
                      {meta.label}
                    </label>
                    <span class="pill">Weight: {meta.weight}</span>
                  </div>
                  <div class="flex items-center gap-2">
                    <input
                      id={sliderId}
                      type="range"
                      min="1"
                      max="10"
                      step="1"
                      value={sliderDisplay(rawValues()[meta.key])}
                      onInput={(event) =>
                        updateRaw(meta.key, event.currentTarget.value)
                      }
                      aria-invalid={fieldInvalid(meta.key) ? "true" : "false"}
                      class={`w-full scroll-mb-24 accent-accent-mint ${
                        fieldInvalid(meta.key)
                          ? "border-rating-danger"
                          : "border-border-subtle"
                      }`}
                    />
                    <input
                      id={valueId}
                      type="text"
                      inputmode="numeric"
                      value={rawValues()[meta.key]}
                      onInput={(event) =>
                        updateRaw(meta.key, event.currentTarget.value)
                      }
                      aria-invalid={fieldInvalid(meta.key) ? "true" : "false"}
                      aria-describedby={
                        fieldInvalid(meta.key) ? errorId : undefined
                      }
                      class={`w-14 scroll-mb-24 rounded border px-2 py-1 text-center text-text-primary ${
                        fieldInvalid(meta.key)
                          ? "border-rating-danger"
                          : "border-border-subtle"
                      }`}
                    />
                  </div>
                  <Show when={fieldInvalid(meta.key)}>
                    <p id={errorId} class="text-sm text-rating-danger">
                      {ATTRIBUTE_ERROR_TEXT}
                    </p>
                  </Show>
                </div>
              );
            }}
          </For>

          <Show when={score()} fallback={
              <p class="rounded-lg border border-error-border bg-error-bg p-3 text-sm text-error-text">
                {SUSPENDED_SCORE_TEXT}
              </p>
            }>
            {(current) => (
              <div class="flex flex-col gap-1 rounded-lg border border-border-subtle bg-surface-inset p-3">
                <div class="flex items-center justify-between">
                  <span class="text-sm text-text-secondary">
                    Live Weighted Overall Score
                  </span>
                  <span class="text-lg font-semibold text-text-primary">
                    {current().overall.toFixed(1)}
                  </span>
                </div>
                <p class="text-xs text-text-muted">{current().formula}</p>
                <p class="text-sm text-rating-good">{VALIDITY_LINE}</p>
              </div>
            )}
          </Show>

          <Show when={invalidAttributes().length > 0}>
            <div
              role="alert"
              class="rounded-lg border border-error-border bg-error-bg p-3 text-error-text"
            >
              <p class="font-semibold">Cannot Save Player</p>
              <ul class="mt-1 list-disc pl-5 text-sm">
                <For each={invalidAttributes()}>
                  {(meta) => (
                    <li>
                      {meta.label} must be an integer between 1 and 10
                    </li>
                  )}
                </For>
              </ul>
            </div>
          </Show>

          <Show when={globalError()}>
            {(message) => (
              <div
                role="alert"
                class="rounded-lg border border-error-border bg-error-bg p-3 text-error-text"
              >
                <p>{message()}</p>
              </div>
            )}
          </Show>

          <div class="flex items-center gap-2">
            <button
              type="submit"
              disabled={submitDisabled()}
              class="rounded bg-accent-mint px-4 py-2 text-accent-on-mint disabled:opacity-50"
            >
              {saving()
                ? "Saving…"
                : mode === "edit"
                  ? "Save Changes"
                  : "Save Player"}
            </button>
            <button
              type="button"
              class="rounded border border-border-subtle px-4 py-2 text-text-secondary"
              onClick={() => props.onClose()}
            >
              Cancel
            </button>
          </div>
        </form>
      </aside>
    </div>
  );
}
