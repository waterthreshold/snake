use std::collections::{HashSet, VecDeque};

use macroquad::rand::gen_range;

use crate::config::{Config, SpeedTier};

#[derive(Clone, Copy, Debug, PartialEq, Eq, Hash)]
pub struct Point {
    pub x: i32,
    pub y: i32,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Direction {
    Up,
    Down,
    Left,
    Right,
}

impl Direction {
    pub fn delta(self) -> Point {
        match self {
            Direction::Up => Point { x: 0, y: -1 },
            Direction::Down => Point { x: 0, y: 1 },
            Direction::Left => Point { x: -1, y: 0 },
            Direction::Right => Point { x: 1, y: 0 },
        }
    }

    pub fn is_opposite(self, other: Direction) -> bool {
        let a = self.delta();
        let b = other.delta();
        a.x + b.x == 0 && a.y + b.y == 0
    }
}

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Status {
    Running,
    Paused,
    GameOver,
}

pub struct SnakeModel {
    pub cfg: Config,
    pub snake: VecDeque<Point>,
    pub obstacles: HashSet<Point>,
    pub dir: Direction,
    pub bait: Point,
    pub score: u32,
    pub high_score: u32,
    pub elapsed_seconds: f32,
    pub status: Status,
}

impl SnakeModel {
    pub fn new(cfg: Config) -> Self {
        let mut m = Self {
            cfg,
            snake: VecDeque::new(),
            obstacles: HashSet::new(),
            dir: Direction::Left,
            bait: Point { x: 0, y: 0 },
            score: 0,
            high_score: 0,
            elapsed_seconds: 0.0,
            status: Status::Running,
        };
        m.reset();
        m
    }

    pub fn reset(&mut self) {
        self.snake.clear();
        self.obstacles.clear();
        self.dir = Direction::Left;
        self.score = 0;
        self.elapsed_seconds = 0.0;
        self.status = Status::Running;

        let start_x = self.cfg.cols / 2 + 3;
        let start_y = self.cfg.rows / 2;
        for i in 0..self.cfg.initial_length as i32 {
            self.snake.push_back(Point {
                x: start_x + i,
                y: start_y,
            });
        }

        self.spawn_bait();
    }

    pub fn head(&self) -> Point {
        self.snake[0]
    }

    pub fn current_tier(&self) -> SpeedTier {
        self.cfg.tier_for_length(self.snake.len())
    }

    pub fn toggle_pause(&mut self) {
        self.status = match self.status {
            Status::Running => Status::Paused,
            Status::Paused => Status::Running,
            Status::GameOver => Status::GameOver,
        };
    }

    pub fn advance_clock(&mut self, dt: f32) {
        if self.status == Status::Running {
            self.elapsed_seconds += dt;
        }
    }

    pub fn spawn_bait(&mut self) {
        let mut occupied: HashSet<Point> =
            HashSet::with_capacity(self.snake.len() + self.obstacles.len());
        for &seg in &self.snake {
            occupied.insert(seg);
        }
        for &obs in &self.obstacles {
            occupied.insert(obs);
        }

        let total = (self.cfg.cols * self.cfg.rows) as usize;
        let mut free = Vec::with_capacity(total.saturating_sub(occupied.len()));
        for x in 0..self.cfg.cols {
            for y in 0..self.cfg.rows {
                let pt = Point { x, y };
                if !occupied.contains(&pt) {
                    free.push(pt);
                }
            }
        }

        if !free.is_empty() {
            let idx = gen_range(0, free.len());
            self.bait = free[idx];
        }
    }

    pub fn step(&mut self, next_dir: Option<Direction>) {
        if self.status != Status::Running {
            return;
        }

        if let Some(d) = next_dir {
            if !d.is_opposite(self.dir) {
                self.dir = d;
            }
        }

        let delta = self.dir.delta();
        let head = self.head();
        let next = Point {
            x: head.x + delta.x,
            y: head.y + delta.y,
        };

        if self.is_collision(next) {
            self.status = Status::GameOver;
            return;
        }

        self.snake.push_front(next);

        if next == self.bait {
            self.score += self.current_tier().points_per_bait;
            if self.score > self.high_score {
                self.high_score = self.score;
            }
            self.spawn_bait();
        } else {
            self.snake.pop_back();
        }
    }

    fn is_collision(&self, pt: Point) -> bool {
        if pt.x < 0 || pt.x >= self.cfg.cols || pt.y < 0 || pt.y >= self.cfg.rows {
            return true;
        }
        if self.obstacles.contains(&pt) {
            return true;
        }
        // Exclude tail tip because it moves out of the way on non-eating steps
        let body_len = self.snake.len().saturating_sub(1);
        for i in 0..body_len {
            if self.snake[i] == pt {
                return true;
            }
        }
        false
    }
}
