import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  // Chỉ dùng cho `npm run dev`; trong Docker thì nginx làm việc này.
  server: { proxy: { "/api": "http://localhost:8080" } },
});
