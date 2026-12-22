import { useNavigate } from "@solidjs/router";
import type { JSX } from "@solidjs/web";

export interface LinkProps {
  href: string;
  class?: string;
  "aria-current"?: "page";
  children: JSX.Element;
  /** Runs before navigation; call `event.stopPropagation()` to isolate from parents. */
  onClick?: (event: MouseEvent) => void;
}

function useOptionalNavigate(): ((href: string) => void) | null {
  try {
    return useNavigate();
  } catch {
    // Rendered outside a Router: fall back to a normal anchor navigation.
    return null;
  }
}

/** In-app anchor that uses router navigation so the shared store persists. */
export default function Link(props: LinkProps) {
  const navigate = useOptionalNavigate();
  return (
    <a
      href={props.href}
      class={props.class}
      aria-current={props["aria-current"]}
      onClick={(event) => {
        props.onClick?.(event);
        if (
          navigate === null ||
          event.defaultPrevented ||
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
