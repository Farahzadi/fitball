import { defineRoutes } from "@solidjs/router";
import App from "./App";
import PlayersPage from "./pages/PlayersPage";
import AttendancePage from "./pages/AttendancePage";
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
        path: "/attendance",
        component: AttendancePage,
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
