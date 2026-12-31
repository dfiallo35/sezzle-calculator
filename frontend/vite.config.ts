import react from "@vitejs/plugin-react";
import { loadEnv } from "vite";
import { defineConfig } from "vitest/config";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "VITE_");

  return {
    plugins: [react()],
    server: {
      proxy: {
        "/api": env.VITE_API_TARGET || "http://127.0.0.1:8080",
      },
    },
    test: {
      environment: "jsdom",
      coverage: {
        provider: "v8",
        include: ["src/features/calculator/{Calculator.tsx,api.ts}"],
        reporter: ["text", "html"],
      },
    },
  };
});
