import { defineConfig } from "mygo-cli"

export default defineConfig({
	name: "mygo-issue-4100",
	identifier: "com.example.mygo-issue-4100",
	version: "0.1.0",
	devUrl: "http://localhost:5173",
	devCommand: "bun run dev:web",
	buildCommand: "bun run build:web",
	frontendDist: "dist",
	out: "build"
})
