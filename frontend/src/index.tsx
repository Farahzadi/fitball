import "./styles.css";
import { createRouter } from "@solidjs/router";
import { render } from "@solidjs/web";
import { routes } from "./router";

const root = document.getElementById("root");

if (!root) {
  throw new Error("Application root element is missing.");
}

const Router = createRouter({ routes });

render(() => <Router>{(props) => props.children}</Router>, root);
