package model

import (
	"math/rand"
	"time"

	"snake_go/internal/config"
)

type Point struct {
	X int
	Y int
}

type Direction int

const (
	DirUp Direction = iota
	DirDown
	DirLeft
	DirRight
)

func (d Direction) Delta() Point {
	switch d {
	case DirUp:
		return Point{0, -1}
	case DirDown:
		return Point{0, 1}
	case DirLeft:
		return Point{-1, 0}
	default:
		return Point{1, 0}
	}
}

func (d Direction) IsOpposite(other Direction) bool {
	a, b := d.Delta(), other.Delta()
	return a.X+b.X == 0 && a.Y+b.Y == 0
}

type Status int

const (
	StatusRunning Status = iota
	StatusPaused
	StatusGameOver
)

// SnakeModel holds pure game state and rules with zero UI dependency.
type SnakeModel struct {
	Cfg            config.Config
	Rng            *rand.Rand
	Snake          []Point
	Obstacles      map[Point]bool // Extension point for future levels/walls
	Dir            Direction
	Bait           Point
	Score          int
	HighScore      int
	ElapsedSeconds float64
	Status         Status
}

func New(cfg config.Config) *SnakeModel {
	src := rand.NewSource(time.Now().UnixNano())
	m := &SnakeModel{
		Cfg:       cfg,
		Rng:       rand.New(src),
		Obstacles: make(map[Point]bool),
	}
	m.Reset()
	return m
}

func (m *SnakeModel) Reset() {
	m.Snake = m.Snake[:0]
	for k := range m.Obstacles {
		delete(m.Obstacles, k)
	}
	m.Dir = DirLeft
	m.Score = 0
	m.ElapsedSeconds = 0
	m.Status = StatusRunning

	startX := m.Cfg.Cols/2 + 3
	startY := m.Cfg.Rows / 2
	for i := 0; i < m.Cfg.InitialLength; i++ {
		m.Snake = append(m.Snake, Point{X: startX + i, Y: startY})
	}

	m.SpawnBait()
}

func (m *SnakeModel) Head() Point {
	return m.Snake[0]
}

func (m *SnakeModel) CurrentTier() config.SpeedTier {
	return m.Cfg.TierForLength(len(m.Snake))
}

func (m *SnakeModel) TogglePause() {
	if m.Status == StatusRunning {
		m.Status = StatusPaused
	} else if m.Status == StatusPaused {
		m.Status = StatusRunning
	}
}

func (m *SnakeModel) AdvanceClock(dt float64) {
	if m.Status == StatusRunning {
		m.ElapsedSeconds += dt
	}
}

func (m *SnakeModel) SpawnBait() {
	occupied := make(map[Point]bool, len(m.Snake)+len(m.Obstacles))
	for _, seg := range m.Snake {
		occupied[seg] = true
	}
	for obs := range m.Obstacles {
		occupied[obs] = true
	}

	free := make([]Point, 0, m.Cfg.Cols*m.Cfg.Rows-len(occupied))
	for x := 0; x < m.Cfg.Cols; x++ {
		for y := 0; y < m.Cfg.Rows; y++ {
			pt := Point{X: x, Y: y}
			if !occupied[pt] {
				free = append(free, pt)
			}
		}
	}

	if len(free) > 0 {
		m.Bait = free[m.Rng.Intn(len(free))]
	}
}

func (m *SnakeModel) Step(nextDir *Direction) {
	if m.Status != StatusRunning {
		return
	}

	if nextDir != nil && !nextDir.IsOpposite(m.Dir) {
		m.Dir = *nextDir
	}

	delta := m.Dir.Delta()
	head := m.Head()
	next := Point{X: head.X + delta.X, Y: head.Y + delta.Y}

	if m.isCollision(next) {
		m.Status = StatusGameOver
		return
	}

	// Prepend new head
	m.Snake = append([]Point{next}, m.Snake...)

	if next == m.Bait {
		m.Score += m.CurrentTier().PointsPerBait
		if m.Score > m.HighScore {
			m.HighScore = m.Score
		}
		m.SpawnBait()
	} else {
		m.Snake = m.Snake[:len(m.Snake)-1]
	}
}

func (m *SnakeModel) isCollision(pt Point) bool {
	if pt.X < 0 || pt.X >= m.Cfg.Cols || pt.Y < 0 || pt.Y >= m.Cfg.Rows {
		return true
	}
	if m.Obstacles[pt] {
		return true
	}
	// Exclude tail tip because it moves out of the way on non-eating steps
	for i := 0; i < len(m.Snake)-1; i++ {
		if m.Snake[i] == pt {
			return true
		}
	}
	return false
}
