# Snake (Go 1.16 + Ebitengine MVC)

A clean, cross-platform Go 1.16 Snake game using **Ebitengine (`ebiten/v2`)** and a decoupled **Model-View-Controller** layout (`internal/config`, `internal/model`, `internal/ui`).

## Project Structure

```text
snake_go_116/
├── go.mod
├── main.go                      # Entry point & wiring
├── README.md
└── internal/
    ├── config/
    │   └── config.go            # Grid size, speed tiers, muted color palette
    ├── model/
    │   └── snake.go             # Pure game state & rules (zero UI imports)
    └── ui/
        └── game.go              # Ebitengine Controller (Update) & View (Draw)
```

## Build & Run

```bash
go mod tidy
go run .
```

Build a standalone single binary:

```bash
go build -o snake .
```

### Linux System Dependencies (X11 / Audio)

On Debian/Ubuntu Linux, Ebitengine requires X11/OpenGL/ALSA development headers to compile:

```bash
sudo apt install libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config
```

## Controls

- **Arrow Keys / WASD**: Move
- **P**: Pause / Resume
- **Space / Enter / R**: Restart after Game Over
