mod config;
mod model;
mod ui;

use macroquad::prelude::*;

fn window_conf() -> Conf {
    let cfg = config::Config::default();
    Conf {
        window_title: "Snake".to_owned(),
        window_width: cfg.window_width(),
        window_height: cfg.window_height(),
        window_resizable: false,
        ..Default::default()
    }
}

#[macroquad::main(window_conf)]
async fn main() {
    let cfg = config::Config::default();
    let mut game = ui::Game::new(cfg);

    loop {
        game.update(get_frame_time());
        game.draw();
        next_frame().await;
    }
}
