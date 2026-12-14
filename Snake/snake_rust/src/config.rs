use macroquad::prelude::Color;

#[derive(Clone, Copy, Debug)]
pub struct Theme {
    pub window_bg: Color,
    pub hud_bg: Color,
    pub board_bg: Color,
    pub grid_line: Color,
    pub snake_head: Color,
    pub snake_body: Color,
    pub bait_fill: Color,
    pub bait_glow: Color,
    pub text_primary: Color,
    pub text_accent: Color,
    pub text_gold: Color,
    pub text_muted: Color,
    pub overlay_bg: Color,
}

#[derive(Clone, Copy, Debug)]
pub struct SpeedTier {
    pub min_length: usize,
    pub tick_seconds: f32,
    pub points_per_bait: u32,
    pub label: &'static str,
}

#[derive(Clone, Debug)]
pub struct Config {
    pub cols: i32,
    pub rows: i32,
    pub cell_size: f32,
    pub hud_height: f32,
    pub padding: f32,
    pub initial_length: usize,
    pub max_input_buffer: usize,
    pub theme: Theme,
    pub speed_tiers: Vec<SpeedTier>,
}

impl Default for Config {
    fn default() -> Self {
        Self {
            cols: 30,
            rows: 18,
            cell_size: 24.0,
            hud_height: 40.0,
            padding: 12.0,
            initial_length: 4,
            max_input_buffer: 2,
            theme: Theme {
                window_bg: Color::from_rgba(0x1E, 0x22, 0x29, 0xFF),
                hud_bg: Color::from_rgba(0x18, 0x1B, 0x20, 0xFF),
                board_bg: Color::from_rgba(0x25, 0x2A, 0x33, 0xFF),
                grid_line: Color::from_rgba(0x2E, 0x34, 0x40, 0xFF),
                snake_head: Color::from_rgba(0x7E, 0xA8, 0x9E, 0xFF),
                snake_body: Color::from_rgba(0x5B, 0x85, 0x7B, 0xFF),
                bait_fill: Color::from_rgba(0xC9, 0x7A, 0x7E, 0xFF),
                bait_glow: Color::from_rgba(0xC9, 0x7A, 0x7E, 0x45),
                text_primary: Color::from_rgba(0xD8, 0xDE, 0xE9, 0xFF),
                text_accent: Color::from_rgba(0xA3, 0xBE, 0x8C, 0xFF),
                text_gold: Color::from_rgba(0xEB, 0xCB, 0x8B, 0xFF),
                text_muted: Color::from_rgba(0x81, 0xA1, 0xC1, 0xFF),
                overlay_bg: Color::from_rgba(0x14, 0x17, 0x1C, 0xB8),
            },
            speed_tiers: vec![
                SpeedTier { min_length: 0, tick_seconds: 0.160, points_per_bait: 10, label: "1.0x" },
                SpeedTier { min_length: 6, tick_seconds: 0.130, points_per_bait: 15, label: "1.2x" },
                SpeedTier { min_length: 10, tick_seconds: 0.105, points_per_bait: 20, label: "1.5x" },
                SpeedTier { min_length: 15, tick_seconds: 0.085, points_per_bait: 30, label: "1.8x" },
                SpeedTier { min_length: 22, tick_seconds: 0.065, points_per_bait: 50, label: "MAX" },
            ],
        }
    }
}

impl Config {
    pub fn board_width(&self) -> f32 {
        self.cols as f32 * self.cell_size
    }

    pub fn board_height(&self) -> f32 {
        self.rows as f32 * self.cell_size
    }

    pub fn window_width(&self) -> i32 {
        (self.board_width() + self.padding * 2.0) as i32
    }

    pub fn window_height(&self) -> i32 {
        (self.hud_height + self.board_height() + self.padding * 2.0) as i32
    }

    pub fn tier_for_length(&self, length: usize) -> SpeedTier {
        let mut selected = self.speed_tiers[0];
        for tier in &self.speed_tiers {
            if length >= tier.min_length {
                selected = *tier;
            }
        }
        selected
    }
}
