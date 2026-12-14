import { defineRoutes } from "@solidjs/router";
import App from "./App";
import PlayersPage from "./pages/PlayersPage";
import GeneratePage from "./pages/GeneratePage";
import HistoryPage from "./pages/HistoryPage";
import DraftResultPage from "./pages/DraftResultPage";

export const routes = defineRoutes([
  {
    path: "/",
    component: App,
    children: [
      {
        path: "/",
        component: PlayersPage,
      },
      {
        path: "/generate",
        component: GeneratePage,
      },
      {
        path: "/history",
        component: HistoryPage,
      },
      {
        path: "/drafts/:draftId",
        component: DraftResultPage,
      },
    ],
  },
]);
