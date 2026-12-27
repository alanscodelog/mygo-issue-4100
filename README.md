# mygo issue 4100 webview repro

Build the frontend once:

```sh
bun install
bun run build:web
```

Default renderer (MyGo picks GSK's Vulkan renderer on a GPU and disables GDK GL):

```sh
go run .
```

GL renderer:

```sh
GSK_RENDERER=gl go run .
```

Drag with the left mouse button to pan the grid. With the default renderer the drag is very slow; with `GSK_RENDERER=gl` it is smooth. Measured in-page with `requestAnimationFrame` during a 6 second pan (948x1035 window at 2x): about 110 ms per frame with the default renderer and about 16.6 ms per frame with `GSK_RENDERER=gl`.
