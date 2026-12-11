import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import Backoffice from "./Backoffice";
import "./styles.css";

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    {window.location.pathname.replace(/\/+$/, "") === "/backoffice" ? <Backoffice /> : <App />}
  </React.StrictMode>,
);
