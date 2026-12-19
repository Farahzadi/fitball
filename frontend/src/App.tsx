import type { RouteSectionProps } from "@solidjs/router";
import { createEffect } from "solid-js";
import { initStore } from "./api/store";
import AppShell from "./components/AppShell";

export default function App(props: RouteSectionProps) {
  createEffect(
    () => true,
    () => {
      void initStore();
    },
  );

  return <AppShell>{props.children}</AppShell>;
}
