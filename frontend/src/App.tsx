import { useNavigate, type RouteSectionProps } from "@solidjs/router";

function A(props: { href: string; children: RouteSectionProps["children"] }) {
  const navigate = useNavigate();
  return (
    <a
      href={props.href}
      onClick={(event) => {
        if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) {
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

export default function App(props: RouteSectionProps) {
  return (
    <div class="app-shell">
      <header>
        <h1>Fitball Draft Teams</h1>
        <nav aria-label="Primary navigation">
          <A href="/">Players</A>
          <A href="/generate">Generate Teams</A>
          <A href="/history">History</A>
        </nav>
      </header>
      <main>{props.children}</main>
    </div>
  );
}
