import React, { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "./index.css";
import App from "./App.tsx";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

// eslint-disable-next-line react-refresh/only-export-components
const ReactQueryDevtoolsWrapper = React.lazy(() =>
  import("@tanstack/react-query-devtools").then((mod) => ({
    default: mod.ReactQueryDevtools,
  }))
);

const queryClient = new QueryClient({
  defaultOptions: {
    // "always" reports a lost connection. By default a request waits for it without a word.
    queries: {
      networkMode: "always",
      refetchOnWindowFocus: false,
      retry: 1,
    },
    mutations: { networkMode: "always" },
  },
});

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <App />
      {import.meta.env.DEV && (
        <React.Suspense fallback={null}>
          <ReactQueryDevtoolsWrapper />
        </React.Suspense>
      )}
    </QueryClientProvider>
  </StrictMode>
);
