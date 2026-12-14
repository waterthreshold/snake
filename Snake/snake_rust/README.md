# Snake (Rust + Macroquad MVC)

A clean, cross-platform Rust Snake game using **Macroquad** and a decoupled **Model-View-Controller** layout (`src/config.rs`, `src/model.rs`, `src/ui.rs`).

## Project Structure

```text
snake_rust/
├── Cargo.toml
├── README.md
└── src/
    ├── main.rs        # Entry point & wiring
    ├── config.rs      # Grid size, speed tiers, muted color palette
    ├── model.rs       # Pure game state & rules (zero UI imports)
    └── ui.rs          # Macroquad Controller (input/step) & View (rendering)
```

## Build & Run

```bash
cargo run
```

Build a release binary:

```bash
cargo build --release
```

### Linux System Dependencies (X11 / OpenGL / Audio)

On Debian/Ubuntu Linux, Macroquad requires X11/OpenGL/ALSA development headers:

```bash
sudo apt install libasound2-dev libx11-dev libxi-dev libgl1-mesa-dev
```

## Controls

- **Arrow Keys / WASD**: Move
- **P**: Pause / Resume
- **Space / Enter / R**: Restart after Game Over
