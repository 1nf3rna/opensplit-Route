# OpenSplit Route

A read-only Markdown viewer for speedrun routes. Run it alongside OpenSplit or on its own. Navigation is manual and does not depend on a timer connection.

## Use

Launch OpenSplit Route to explore the [example route](example.md). Choose **Open route** to load a UTF-8 `.md`, `.markdown`, or `.mdown` file. You can also pass the file path at launch.

```sh
./build/bin/OpenSplit-Route "/path/to/my route.md"
```

- Jump between headings with the dropdown or **←** and **→**. Jumping to a collapsed heading opens its parent sections.
- Tick Markdown checklist items during the run. **Reset** restores the original checkmarks. Opening or reloading a document clears temporary changes. The viewer never writes to your notes.
- Use **A−** and **A+** to resize text and the pin to request an always-on-top window.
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

Use Go 1.25.7 or newer, Wails v2 and the platform dependencies reported by `wails doctor`. The frontend is embedded directly in the executable and requires no Node build.

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
go test ./...
wails build
```

On Linux with GTK 3 and WebKitGTK 4.1, use `wails build -tags webkit2_41`. Look in `build/bin/` for the application.
