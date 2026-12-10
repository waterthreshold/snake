package config

import "image/color"

// Theme defines the muted dark-slate color palette.
type Theme struct {
	WindowBg    color.RGBA
	HudBg       color.RGBA
	BoardBg     color.RGBA
	GridLine    color.RGBA
	SnakeHead   color.RGBA
	SnakeBody   color.RGBA
	BaitFill    color.RGBA
	BaitGlow    color.RGBA
	TextPrimary color.RGBA
	TextAccent  color.RGBA
	TextGold    color.RGBA
	TextMuted   color.RGBA
	OverlayBg   color.RGBA
}

// SpeedTier defines tick rate and scoring by snake length.
type SpeedTier struct {
	MinLength     int
	TickSeconds   float64
	PointsPerBait int
	Label         string
}

// Config holds static game parameters.
type Config struct {
	Cols           int
	Rows           int
	CellSize       int
	HudHeight      int
	Padding        int
	InitialLength  int
	MaxInputBuffer int
	Theme          Theme
	SpeedTiers     []SpeedTier
}

func Default() Config {
	return Config{
		Cols:           30,
		Rows:           18,
		CellSize:       24,
		HudHeight:      40,
		Padding:        12,
		InitialLength:  4,
		MaxInputBuffer: 2,
		Theme: Theme{
			WindowBg:    color.RGBA{R: 0x1E, G: 0x22, B: 0x29, A: 0xFF},
			HudBg:       color.RGBA{R: 0x18, G: 0x1B, B: 0x20, A: 0xFF},
			BoardBg:     color.RGBA{R: 0x25, G: 0x2A, B: 0x33, A: 0xFF},
			GridLine:    color.RGBA{R: 0x2E, G: 0x34, B: 0x40, A: 0xFF},
			SnakeHead:   color.RGBA{R: 0x7E, G: 0xA8, B: 0x9E, A: 0xFF},
			SnakeBody:   color.RGBA{R: 0x5B, G: 0x85, B: 0x7B, A: 0xFF},
			BaitFill:    color.RGBA{R: 0xC9, G: 0x7A, B: 0x7E, A: 0xFF},
			BaitGlow:    color.RGBA{R: 0xC9, G: 0x7A, B: 0x7E, A: 0x45},
			TextPrimary: color.RGBA{R: 0xD8, G: 0xDE, B: 0xE9, A: 0xFF},
			TextAccent:  color.RGBA{R: 0xA3, G: 0xBE, B: 0x8C, A: 0xFF},
			TextGold:    color.RGBA{R: 0xEB, G: 0xCB, B: 0x8B, A: 0xFF},
			TextMuted:   color.RGBA{R: 0x81, G: 0xA1, B: 0xC1, A: 0xFF},
			OverlayBg:   color.RGBA{R: 0x14, G: 0x17, B: 0x1C, A: 0xB8},
		},
		SpeedTiers: []SpeedTier{
			{MinLength: 0, TickSeconds: 0.160, PointsPerBait: 10, Label: "1.0x"},
			{MinLength: 6, TickSeconds: 0.130, PointsPerBait: 15, Label: "1.2x"},
			{MinLength: 10, TickSeconds: 0.105, PointsPerBait: 20, Label: "1.5x"},
			{MinLength: 15, TickSeconds: 0.085, PointsPerBait: 30, Label: "1.8x"},
			{MinLength: 22, TickSeconds: 0.065, PointsPerBait: 50, Label: "MAX"},
		},
	}
}

func (c Config) BoardWidth() int {
	return c.Cols * c.CellSize
}

func (c Config) BoardHeight() int {
	return c.Rows * c.CellSize
}

func (c Config) WindowWidth() int {
	return c.BoardWidth() + c.Padding*2
}

func (c Config) WindowHeight() int {
	return c.HudHeight + c.BoardHeight() + c.Padding*2
}

func (c Config) TierForLength(length int) SpeedTier {
	selected := c.SpeedTiers[0]
	for _, tier := range c.SpeedTiers {
		if length >= tier.MinLength {
			selected = tier
		}
	}
	return selected
}
