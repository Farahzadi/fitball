import { createSignal, For, Show, untrack } from "solid-js";
import {
  ApiClientError,
  createPlayer,
  updatePlayer,
} from "../api/client";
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
  strength: 50,
  speed: 50,
  stamina: 50,
  dribble: 50,
  shooting: 50,
  passing: 50,
  intelligence: 50,
  defence: 50,
  goalkeeper: 50,
});

const attributeMessage = (name: string) =>
  `${name} must be an integer between 1 and 100.`;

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
      if (!Number.isInteger(value) || value < 1 || value > 100) {
        errors[`attributes.${attributeName}`] = attributeMessage(attributeName);
      }
    }
    setFieldErrors(errors);
    if (Object.keys(errors).length > 0) {
      return null;
    }
    return { name: trimmedName, attributes: { ...attributes() } };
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
    <form onSubmit={submit} novalidate>
      <h2>{props.player ? "Edit player" : "Create player"}</h2>
      <Show when={globalError()}>
        {(message) => <p role="alert">{message()}</p>}
      </Show>

      <div>
        <label for="player-name">Name</label>
        <input
          id="player-name"
          name="name"
          type="text"
          required
          value={name()}
          onInput={(event) => setName(event.currentTarget.value)}
          aria-invalid={fieldErrors().name ? "true" : "false"}
          aria-describedby={fieldErrors().name ? "player-name-error" : undefined}
        />
        <Show when={fieldErrors().name}>
          {(message) => (
            <p id="player-name-error" role="alert">
              {message()}
            </p>
          )}
        </Show>
      </div>

      <For each={attributeNames}>
        {(attributeName) => {
          const field = `attributes.${attributeName}`;
          const inputID = `player-${attributeName}`;
          const errorID = `${inputID}-error`;
          return (
            <div>
              <label for={inputID}>
                {attributeName[0]!.toUpperCase() + attributeName.slice(1)}
              </label>
              <input
                id={inputID}
                name={field}
                type="number"
                required
                min="1"
                max="100"
                step="1"
                inputmode="numeric"
                value={Number.isFinite(attributes()[attributeName]) ? attributes()[attributeName] : ""}
                onInput={(event) =>
                  updateAttribute(attributeName, event.currentTarget.valueAsNumber)
                }
                aria-invalid={fieldErrors()[field] ? "true" : "false"}
                aria-describedby={fieldErrors()[field] ? errorID : `${inputID}-hint`}
              />
              <small id={`${inputID}-hint`}>Integer from 1 to 100</small>
              <Show when={fieldErrors()[field]}>
                {(message) => (
                  <p id={errorID} role="alert">
                    {message()}
                  </p>
                )}
              </Show>
            </div>
          );
        }}
      </For>

      <button type="submit" disabled={saving()}>
        {saving() ? "Saving…" : props.player ? "Save changes" : "Create player"}
      </button>
      <Show when={props.onCancel}>
        <button type="button" onClick={() => props.onCancel?.()}>
          Cancel
        </button>
      </Show>
      <Show when={savedPlayer() ?? props.player}>
        {(player) => <output aria-live="polite">Overall: {player().overall}</output>}
      </Show>
    </form>
  );
}
