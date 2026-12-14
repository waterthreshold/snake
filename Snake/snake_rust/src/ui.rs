use std::collections::VecDeque;

use macroquad::prelude::*;

use crate::config::Config;
use crate::model::{Direction, SnakeModel, Status};

pub struct Game {
    cfg: Config,
    model: SnakeModel,
    input_queue: VecDeque<Direction>,
    step_accum: f32,
}

impl Game {
    pub fn new(cfg: Config) -> Self {
        let model = SnakeModel::new(cfg.clone());
        Self {
            cfg,
            model,
            input_queue: VecDeque::new(),
            step_accum: 0.0,
        }
    }

    pub fn update(&mut self, dt: f32) {
        self.handle_input();

        if self.model.status != Status::Running {
            return;
        }

        self.model.advance_clock(dt);
        self.step_accum += dt;

        let interval = self.model.current_tier().tick_seconds;
        if self.step_accum >= interval {
            self.step_accum -= interval;
            let next_dir = self.input_queue.pop_front();
            self.model.step(next_dir);
        }
    }

    fn handle_input(&mut self) {
        if self.model.status == Status::GameOver {
            if is_key_pressed(KeyCode::Space)
                || is_key_pressed(KeyCode::Enter)
                || is_key_pressed(KeyCode::R)
            {
                self.input_queue.clear();
                self.step_accum = 0.0;
                self.model.reset();
            }
            return;
        }

        if is_key_pressed(KeyCode::P) {
            self.model.toggle_pause();
            return;
        }

        if self.model.status != Status::Running {
            return;
        }

        let requested = if is_key_pressed(KeyCode::Up) || is_key_pressed(KeyCode::W) {
            Some(Direction::Up)
        } else if is_key_pressed(KeyCode::Down) || is_key_pressed(KeyCode::S) {
            Some(Direction::Down)
        } else if is_key_pressed(KeyCode::Left) || is_key_pressed(KeyCode::A) {
            Some(Direction::Left)
        } else if is_key_pressed(KeyCode::Right) || is_key_pressed(KeyCode::D) {
            Some(Direction::Right)
        } else {
            None
        };

        if let Some(req) = requested {
            let ref_dir = self
                .input_queue
                .back()
                .copied()
                .unwrap_or(self.model.dir);

            if req != ref_dir
                && !req.is_opposite(ref_dir)
                && self.input_queue.len() < self.cfg.max_input_buffer
            {
                self.input_queue.push_back(req);
            }
        }
    }

    pub fn draw(&self) {
        let theme = self.cfg.theme;
        clear_background(theme.window_bg);

        // 1. Top HUD Bar
        draw_rectangle(
            0.0,
            0.0,
            self.cfg.window_width() as f32,
            self.cfg.hud_height,
            theme.hud_bg,
        );
        let hud_text = format!(
            "SCORE: {}      BEST: {}      TIME: {}s      SPEED: {}",
            self.model.score,
            self.model.high_score,
            self.model.elapsed_seconds as u32,
            self.model.current_tier().label,
        );
        draw_text(&hud_text, 16.0, 25.0, 20.0, theme.text_primary);

        // 2. Board Background & Grid
        let bx0 = self.cfg.padding;
        let by0 = self.cfg.hud_height + self.cfg.padding;
        let bw = self.cfg.board_width();
        let bh = self.cfg.board_height();
        let cs = self.cfg.cell_size;

        draw_rectangle(bx0, by0, bw, bh, theme.board_bg);

        for x in 0..=self.cfg.cols {
            let px = bx0 + x as f32 * cs;
            draw_line(px, by0, px, by0 + bh, 1.0, theme.grid_line);
        }
        for y in 0..=self.cfg.rows {
            let py = by0 + y as f32 * cs;
            draw_line(bx0, py, bx0 + bw, py, 1.0, theme.grid_line);
        }

        // 3. Obstacles (future extension)
        for obs in &self.model.obstacles {
            let ox = bx0 + obs.x as f32 * cs + 2.0;
            let oy = by0 + obs.y as f32 * cs + 2.0;
            draw_rectangle(ox, oy, cs - 4.0, cs - 4.0, theme.text_muted);
        }

        // 4. Bait (glow + core)
        let cx = bx0 + (self.model.bait.x as f32 + 0.5) * cs;
        let cy = by0 + (self.model.bait.y as f32 + 0.5) * cs;
        draw_circle(cx, cy, cs * 0.46, theme.bait_glow);
        draw_circle(cx, cy, cs * 0.33, theme.bait_fill);

        // 5. Snake Segments & Eyes
        for (i, seg) in self.model.snake.iter().enumerate().rev() {
            let is_head = i == 0;
            let pad = if is_head { 1.0 } else { 2.0 };
            let c = if is_head {
                theme.snake_head
            } else {
                theme.snake_body
            };

            let sx = bx0 + seg.x as f32 * cs + pad;
            let sy = by0 + seg.y as f32 * cs + pad;
            let size = cs - pad * 2.0;
            draw_rectangle(sx, sy, size, size, c);

            if is_head {
                self.draw_eyes(sx, sy, size);
            }
        }

        // 6. Pause / Game Over Overlay
        if self.model.status == Status::Paused || self.model.status == Status::GameOver {
            draw_rectangle(bx0, by0, bw, bh, theme.overlay_bg);

            let (title, sub) = match self.model.status {
                Status::GameOver => (
                    "GAME OVER".to_owned(),
                    format!(
                        "Final Score: {}  |  Press SPACE / ENTER / R to Restart",
                        self.model.score
                    ),
                ),
                Status::Paused => ("PAUSED".to_owned(), "Press P to Resume".to_owned()),
                Status::Running => (String::new(), String::new()),
            };

            let center_x = bx0 + bw * 0.5;
            let center_y = by0 + bh * 0.5;
            let title_dims = measure_text(&title, None, 28, 1.0);
            let sub_dims = measure_text(&sub, None, 18, 1.0);

            draw_text(
                &title,
                center_x - title_dims.width * 0.5,
                center_y - 12.0,
                28.0,
                theme.text_gold,
            );
            draw_text(
                &sub,
                center_x - sub_dims.width * 0.5,
                center_y + 16.0,
                18.0,
                theme.text_primary,
            );
        }
    }

    fn draw_eyes(&self, x0: f32, y0: f32, size: f32) {
        let eye_color = Color::from_rgba(0x18, 0x1B, 0x20, 0xFF);
        let (e1x, e1y, e2x, e2y) = match self.model.dir {
            Direction::Up => (x0 + 5.0, y0 + 5.0, x0 + size - 5.0, y0 + 5.0),
            Direction::Down => (x0 + 5.0, y0 + size - 5.0, x0 + size - 5.0, y0 + size - 5.0),
            Direction::Left => (x0 + 5.0, y0 + 5.0, x0 + 5.0, y0 + size - 5.0),
            Direction::Right => (x0 + size - 5.0, y0 + 5.0, x0 + size - 5.0, y0 + size - 5.0),
        };

        draw_circle(e1x, e1y, 2.0, eye_color);
        draw_circle(e2x, e2y, 2.0, eye_color);
    }
}
