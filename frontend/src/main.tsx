import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./index.css";
import App from "./App.tsx";

// Dynamically adjust body height based on visual viewport
if (typeof window !== "undefined" && window.visualViewport) {
  const updateBodyHeight = () => {
    document.body.style.height = `${window.visualViewport!.height}px`;
  };

  // Set initial height when the app loads
  updateBodyHeight();

  // Listen for viewport size changes
  window.visualViewport.addEventListener("resize", updateBodyHeight);
}

// Prevent scrolling
window.addEventListener("scroll", () => {
  if (window.scrollY > 0) window.scrollTo(0, 0);
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
