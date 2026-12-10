package ui

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"snake_go/internal/config"
	"snake_go/internal/model"
)

// Game implements ebiten.Game and acts as Controller + View over SnakeModel.
type Game struct {
	cfg        config.Config
	model      *model.SnakeModel
	inputQueue []model.Direction
	stepAccum  float64
}

func NewGame(cfg config.Config, m *model.SnakeModel) *Game {
	return &Game{
		cfg:        cfg,
		model:      m,
		inputQueue: make([]model.Direction, 0, cfg.MaxInputBuffer),
	}
}

func (g *Game) Update() error {
	g.handleInput()

	if g.model.Status != model.StatusRunning {
		return nil
	}
	tps := ebiten.MaxTPS()
	if tps <= 0 {
		tps = 60
	}
	dt := 1.0 / float64(tps)
	g.model.AdvanceClock(dt)
	g.stepAccum += dt

	interval := g.model.CurrentTier().TickSeconds
	if g.stepAccum >= interval {
		g.stepAccum -= interval
		var nextDir *model.Direction
		if len(g.inputQueue) > 0 {
			d := g.inputQueue[0]
			g.inputQueue = g.inputQueue[1:]
			nextDir = &d
		}
		g.model.Step(nextDir)
	}

	return nil
}

func (g *Game) handleInput() {
	if g.model.Status == model.StatusGameOver {
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
			inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
			inpututil.IsKeyJustPressed(ebiten.KeyR) {
			g.inputQueue = g.inputQueue[:0]
			g.stepAccum = 0
			g.model.Reset()
		}
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.model.TogglePause()
		return
	}

	if g.model.Status != model.StatusRunning {
		return
	}

	var requested *model.Direction
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowUp), inpututil.IsKeyJustPressed(ebiten.KeyW):
		d := model.DirUp
		requested = &d
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowDown), inpututil.IsKeyJustPressed(ebiten.KeyS):
		d := model.DirDown
		requested = &d
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft), inpututil.IsKeyJustPressed(ebiten.KeyA):
		d := model.DirLeft
		requested = &d
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowRight), inpututil.IsKeyJustPressed(ebiten.KeyD):
		d := model.DirRight
		requested = &d
	}

	if requested == nil {
		return
	}

	refDir := g.model.Dir
	if len(g.inputQueue) > 0 {
		refDir = g.inputQueue[len(g.inputQueue)-1]
	}

	if *requested != refDir && !requested.IsOpposite(refDir) {
		if len(g.inputQueue) < g.cfg.MaxInputBuffer {
			g.inputQueue = append(g.inputQueue, *requested)
		}
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	theme := g.cfg.Theme
	screen.Fill(theme.WindowBg)

	// 1. Top HUD Bar
	drawRect(screen, 0, 0, float64(g.cfg.WindowWidth()), float64(g.cfg.HudHeight), theme.HudBg)
	hudText := fmt.Sprintf(
		"SCORE: %d      BEST: %d      TIME: %ds      SPEED: %s",
		g.model.Score,
		g.model.HighScore,
		int(g.model.ElapsedSeconds),
		g.model.CurrentTier().Label,
	)
	ebitenutil.DebugPrintAt(screen, hudText, 16, 12)

	// 2. Board Background & Grid
	bx0 := float64(g.cfg.Padding)
	by0 := float64(g.cfg.HudHeight + g.cfg.Padding)
	bw := float64(g.cfg.BoardWidth())
	bh := float64(g.cfg.BoardHeight())
	cs := float64(g.cfg.CellSize)

	drawRect(screen, bx0, by0, bw, bh, theme.BoardBg)

	for x := 0; x <= g.cfg.Cols; x++ {
		px := bx0 + float64(x)*cs
		drawLine(screen, px, by0, px, by0+bh, 1, theme.GridLine)
	}
	for y := 0; y <= g.cfg.Rows; y++ {
		py := by0 + float64(y)*cs
		drawLine(screen, bx0, py, bx0+bw, py, 1, theme.GridLine)
	}

	// 3. Obstacles (future extension)
	for obs := range g.model.Obstacles {
		ox := bx0 + float64(obs.X)*cs + 2
		oy := by0 + float64(obs.Y)*cs + 2
		drawRect(screen, ox, oy, cs-4, cs-4, theme.TextMuted)
	}

	// 4. Bait (glow + core)
	cx := bx0 + (float64(g.model.Bait.X)+0.5)*cs
	cy := by0 + (float64(g.model.Bait.Y)+0.5)*cs
	drawCircle(screen, cx, cy, cs*0.46, theme.BaitGlow)
	drawCircle(screen, cx, cy, cs*0.33, theme.BaitFill)

	// 5. Snake Segments & Eyes
	for i := len(g.model.Snake) - 1; i >= 0; i-- {
		seg := g.model.Snake[i]
		isHead := i == 0
		pad := float64(2)
		c := theme.SnakeBody
		if isHead {
			pad = 1
			c = theme.SnakeHead
		}

		sx := bx0 + float64(seg.X)*cs + pad
		sy := by0 + float64(seg.Y)*cs + pad
		size := cs - pad*2
		drawRect(screen, sx, sy, size, size, c)

		if isHead {
			g.drawEyes(screen, sx, sy, size)
		}
	}

	// 6. Pause / Game Over Overlay
	if g.model.Status == model.StatusPaused || g.model.Status == model.StatusGameOver {
		drawRect(screen, bx0, by0, bw, bh, theme.OverlayBg)

		var title, sub string
		if g.model.Status == model.StatusGameOver {
			title = "GAME OVER"
			sub = fmt.Sprintf("Final Score: %d  |  Press SPACE / ENTER / R to Restart", g.model.Score)
		} else {
			title = "PAUSED"
			sub = "Press P to Resume"
		}

		ebitenutil.DebugPrintAt(screen, title, int(bx0+bw/2)-len(title)*3, int(by0+bh/2)-16)
		ebitenutil.DebugPrintAt(screen, sub, int(bx0+bw/2)-len(sub)*3, int(by0+bh/2)+8)
	}
}

func (g *Game) drawEyes(screen *ebiten.Image, x0, y0, size float64) {
	eyeColor := color.RGBA{R: 0x18, G: 0x1B, B: 0x20, A: 0xFF}
	var e1x, e1y, e2x, e2y float64

	switch g.model.Dir {
	case model.DirUp:
		e1x, e1y = x0+5, y0+5
		e2x, e2y = x0+size-5, y0+5
	case model.DirDown:
		e1x, e1y = x0+5, y0+size-5
		e2x, e2y = x0+size-5, y0+size-5
	case model.DirLeft:
		e1x, e1y = x0+5, y0+5
		e2x, e2y = x0+5, y0+size-5
	default: // DirRight
		e1x, e1y = x0+size-5, y0+5
		e2x, e2y = x0+size-5, y0+size-5
	}

	drawCircle(screen, e1x, e1y, 2, eyeColor)
	drawCircle(screen, e2x, e2y, 2, eyeColor)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.cfg.WindowWidth(), g.cfg.WindowHeight()
}

func drawRect(screen *ebiten.Image, x, y, w, h float64, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	img := ebiten.NewImage(int(math.Max(1, math.Round(w))), int(math.Max(1, math.Round(h))))
	img.Fill(c)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	screen.DrawImage(img, op)
}

func drawLine(screen *ebiten.Image, x1, y1, x2, y2, width float64, c color.RGBA) {
	dx := x2 - x1
	dy := y2 - y1
	length := math.Hypot(dx, dy)
	if length == 0 {
		return
	}
	img := ebiten.NewImage(int(math.Max(1, math.Round(length))), int(math.Max(1, math.Round(width))))
	img.Fill(c)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Rotate(math.Atan2(dy, dx))
	op.GeoM.Translate(x1, y1)
	screen.DrawImage(img, op)
}

func drawCircle(screen *ebiten.Image, cx, cy, r float64, c color.RGBA) {
	if r <= 0 {
		return
	}
	size := int(math.Ceil(r * 2))
	if size < 1 {
		size = 1
	}
	img := ebiten.NewImage(size, size)
	half := float64(size) / 2.0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := (float64(x) + 0.5) - half
			dy := (float64(y) + 0.5) - half
			if dx*dx+dy*dy <= r*r {
				img.Set(x, y, c)
			}
		}
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(cx-half, cy-half)
	screen.DrawImage(img, op)
}
