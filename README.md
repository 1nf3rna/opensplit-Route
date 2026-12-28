# OpenSplit Route

A read-only Markdown viewer for speedrun routes. Run it alongside OpenSplit or on its own. Navigation is manual and does not depend on a timer connection.

## Use

Launch OpenSplit Route to explore the [example route](example.md). Choose **Open route** to load a UTF-8 `.md`, `.markdown`, or `.mdown` file. The file picker starts in `OpenSplit/Routes` under your user configuration directory (typically `~/.config/OpenSplit/Routes` on Linux) and creates the folder if needed. You can also pass the file path at launch.

```sh
./build/bin/OpenSplit-Route "/path/to/my route.md"
```

- Jump between headings with the dropdown or **←** and **→**. Jumping to a collapsed heading opens its parent sections.
- Tick Markdown checklist items during the run. **Reset** restores the original checkmarks. Opening or reloading a document clears temporary changes. The viewer never writes to your notes.
- Use **A−** and **A+** to resize text and the pin to request an always-on-top window. On Linux, pinning requires X11.
- Use **Ctrl+O** to open a route and **Ctrl+R** to reload after editing. On macOS use **⌘**. Shortcuts work while the viewer has focus.

## Route format

Use ordinary Markdown headings, lists, tables, block quotes, code, task lists and links to headings. To make optional instructions collapsible, put a blank line between the summary and the Markdown body.

```markdown
## Ridge

- [ ] Equip the rope
- [ ] Take the lift

<details>
<summary>Missed the lift?</summary>

Climb the ladder on the **left**.

</details>
```

Routes are limited to 4 MiB. Use relative paths like `![Map](maps/ridge.png)` for PNG, JPEG, GIF or WebP images inside the route directory (16 MiB total). Unavailable images display their alt text. The viewer filters embedded HTML and omits scripts, remote images and external navigation.

## Build

Use Go 1.26.8 or newer and the Wails v3.2.0 CLI. Install the platform dependencies reported by `wails3 doctor`. Linux builds use GTK 4 and WebKitGTK 6.0. The frontend is embedded directly in the executable and requires no Node build.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0
wails3 doctor
go test ./...
wails3 build
```

The executable is written to `build/bin/`. To build the Windows executable from Linux, run `wails3 build GOOS=windows`.

With Go Task installed, use `task build` for a production build or `task dev` to run the viewer in development mode. Use `task --watch dev` to restart on Go, frontend, or example route changes. To open a specific route, run `task dev -- "my route.md"`.
