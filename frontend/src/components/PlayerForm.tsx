import { createSignal, For, Show, untrack } from "solid-js";
import {
  ApiClientError,
  createPlayer,
  updatePlayer,
} from "../api/client";
import {
  ATTRIBUTE_META,
  overallFromAttributes,
  weightedSum,
} from "../presentation/players";
import type { Attributes, Player, PlayerInput } from "../types";

const attributeNames = [
  "strength",
  "speed",
  "stamina",
  "dribble",
  "shooting",
  "passing",
  "intelligence",
  "defence",
  "goalkeeper",
] as const;

type AttributeName = (typeof attributeNames)[number];
type FieldErrors = Readonly<Record<string, string>>;

const defaultAttributes = (): Attributes => ({
  strength: 5,
  speed: 5,
  stamina: 5,
  dribble: 5,
  shooting: 5,
  passing: 5,
  intelligence: 5,
  defence: 5,
  goalkeeper: 5,
});

const attributeMessage = (name: string) =>
  `${name} must be an integer between 1 and 10.`;

const inputClass = (hasError: boolean) =>
  [
    "w-full rounded-lg border bg-surface-inset px-3 py-2 text-text-primary",
    "focus:border-accent-mint focus:outline-none focus:ring-2 focus:ring-accent-mint",
    hasError ? "border-error-border" : "border-border-subtle",
  ].join(" ");

export interface PlayerFormProps {
  player?: Player;
  onSaved?: (player: Player) => void | Promise<void>;
  onCancel?: () => void;
}

export default function PlayerForm(props: PlayerFormProps) {
  const [name, setName] = createSignal(
    untrack(() => props.player?.name) ?? "",
  );
  const [attributes, setAttributes] = createSignal<Attributes>(
    untrack(() =>
      props.player ? { ...props.player.attributes } : defaultAttributes()
    ),
  );
  const [fieldErrors, setFieldErrors] = createSignal<FieldErrors>({});
  const [globalError, setGlobalError] = createSignal<string | null>(null);
  const [saving, setSaving] = createSignal(false);
  const [savedPlayer, setSavedPlayer] = createSignal<Player | null>(null);

  const validate = (): PlayerInput | null => {
    const errors: Record<string, string> = {};
    const trimmedName = name().trim();
    if (trimmedName === "") {
      errors.name = "name must not be blank.";
    }
    for (const attributeName of attributeNames) {
      const value = attributes()[attributeName];
      if (!Number.isInteger(value) || value < 1 || value > 10) {
        errors[`attributes.${attributeName}`] = attributeMessage(attributeName);
      }
    }
    setFieldErrors(errors);
    if (Object.keys(errors).length > 0) {
      return null;
    }
    return { name: trimmedName, attributes: { ...attributes() } };
  };

  const attributesValid = () =>
    attributeNames.every((attributeName) => {
      const value = attributes()[attributeName];
      return Number.isInteger(value) && value >= 1 && value <= 10;
    });

  const scoreText = () => {
    if (!attributesValid()) {
      return "Calculation suspended due to invalid attribute";
    }
    const saved = savedPlayer();
    if (saved !== null) {
      return `Overall: ${saved.overall}`;
    }
    return `Overall: ${overallFromAttributes(attributes()).toFixed(1)}`;
  };

  const submit = async (event: SubmitEvent) => {
    event.preventDefault();
    setGlobalError(null);
    setSavedPlayer(null);
    const input = validate();
    if (!input || saving()) {
      return;
    }

    setSaving(true);
    try {
      const player = props.player
        ? await updatePlayer(props.player.id, input)
        : await createPlayer(input);
      setSavedPlayer(player);
      setFieldErrors({});
      await props.onSaved?.(player);
    } catch (error) {
      if (error instanceof ApiClientError) {
        setFieldErrors(error.fieldErrors);
        setGlobalError(error.globalMessage);
      } else {
        setGlobalError("Unable to save player. Please try again.");
      }
    } finally {
      setSaving(false);
    }
  };

  const updateAttribute = (attributeName: AttributeName, value: number) => {
    setAttributes((current) => ({ ...current, [attributeName]: value }));
  };

  return (
    <form onSubmit={submit} novalidate class="space-y-4">
      <h2 class="text-lg font-semibold text-text-primary">
        {props.player ? "Edit player" : "Create player"}
      </h2>
      <Show when={globalError()}>
        {(message) => (
          <p
            role="alert"
            class="rounded-lg border border-error-border bg-error-bg p-3 text-sm text-error-text"
          >
            {message()}
          </p>
        )}
      </Show>

      <div class="space-y-1">
        <label for="player-name" class="text-sm text-text-secondary">
          Name
        </label>
        <input
          id="player-name"
          name="name"
          type="text"
          required
          class={inputClass(Boolean(fieldErrors().name))}
          value={name()}
          onInput={(event) => setName(event.currentTarget.value)}
          aria-invalid={fieldErrors().name ? "true" : "false"}
          aria-describedby={fieldErrors().name ? "player-name-error" : undefined}
        />
        <Show when={fieldErrors().name}>
          {(message) => (
            <p
              id="player-name-error"
              role="alert"
              class="mt-1 text-sm text-error-text"
            >
              {message()}
            </p>
          )}
        </Show>
      </div>

      <For each={ATTRIBUTE_META}>
        {(meta) => {
          const attributeName = meta.key;
          const field = `attributes.${attributeName}`;
          const inputID = `player-${attributeName}`;
          const errorID = `${inputID}-error`;
          return (
            <div class="space-y-1">
              <label for={inputID} class="text-sm text-text-secondary">
                {meta.label}{" "}
                <span class="pill ml-1">Weight: {meta.weight}</span>
              </label>
              <input
                id={inputID}
                name={field}
                type="number"
                required
                min="1"
                max="10"
                step="1"
                inputmode="numeric"
                class={inputClass(Boolean(fieldErrors()[field]))}
                value={Number.isFinite(attributes()[attributeName]) ? attributes()[attributeName] : ""}
                onInput={(event) =>
                  updateAttribute(attributeName, event.currentTarget.valueAsNumber)
                }
                aria-invalid={fieldErrors()[field] ? "true" : "false"}
                aria-describedby={fieldErrors()[field] ? errorID : `${inputID}-hint`}
              />
              <small
                id={`${inputID}-hint`}
                class="block text-xs text-text-muted"
              >
                Integer from 1 to 10
              </small>
              <Show when={fieldErrors()[field]}>
                {(message) => (
                  <p
                    id={errorID}
                    role="alert"
                    class="mt-1 text-sm text-error-text"
                  >
                    {message()}
                  </p>
                )}
              </Show>
            </div>
          );
        }}
      </For>

      <div class="flex items-center gap-2">
        <button
          type="submit"
          disabled={saving()}
          class="rounded-lg bg-accent-mint px-4 py-2 font-medium text-accent-on-mint disabled:cursor-not-allowed disabled:opacity-50"
        >
          {saving() ? "Saving…" : props.player ? "Save changes" : "Create player"}
        </button>
        <Show when={props.onCancel}>
          <button
            type="button"
            class="rounded-lg border border-border-strong px-4 py-2 text-text-secondary hover:text-text-primary"
            onClick={() => props.onCancel?.()}
          >
            Cancel
          </button>
        </Show>
      </div>

      <div>
        <output
          id="player-overall"
          aria-live="polite"
          class="block text-sm text-text-primary"
        >
          {scoreText()}
        </output>
        <Show when={attributesValid()}>
          <p id="player-formula" class="text-xs text-text-muted">
            {weightedSum(attributes())} ÷ 24
          </p>
        </Show>
      </div>
    </form>
  );
}
