using System;
using System.Collections.Generic;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.Windows.Forms;

namespace Snake
{
    public partial class Form1 : Form
    {
        private const int Cols = 30;
        private const int Rows = 18;
        private const int CellSize = 24;

        private enum Direction { Up, Down, Left, Right }

        private readonly List<Point> _snake = new List<Point>();
        private readonly Queue<Direction> _inputQueue = new Queue<Direction>();
        private readonly Random _rng = new Random();

        private Direction _currentDir = Direction.Left;
        private Point _bait;
        private int _score = 0;
        private int _highScore = 0;
        private int _elapsedSeconds = 0;
        private bool _isGameOver = false;
        private bool _isPaused = false;

        // Color Palette (Modern Dark Slate & Neon)
        private readonly Color _bgColor = Color.FromArgb(24, 26, 32);
        private readonly Color _gridColor = Color.FromArgb(34, 38, 46);
        private readonly Color _headColor = Color.FromArgb(52, 211, 153);
        private readonly Color _bodyColor = Color.FromArgb(16, 185, 129);
        private readonly Color _baitColor = Color.FromArgb(244, 63, 94);

        public Form1()
        {
            InitializeComponent();
            this.DoubleBuffered = true;
            this.KeyPreview = true;

            // Enable double buffering on the game canvas to eliminate flicker
            typeof(Panel).InvokeMember("DoubleBuffered",
                System.Reflection.BindingFlags.SetProperty |
                System.Reflection.BindingFlags.Instance |
                System.Reflection.BindingFlags.NonPublic,
                null, gameCanvas, new object[] { true });

            StartNewGame();
        }

        private void StartNewGame()
        {
            _snake.Clear();
            _inputQueue.Clear();
            _currentDir = Direction.Left;
            _score = 0;
            _elapsedSeconds = 0;
            _isGameOver = false;
            _isPaused = false;

            // Initial snake position (4 segments)
            int startX = 18;
            int startY = 9;
            for (int i = 0; i < 4; i++)
            {
                _snake.Add(new Point(startX + i, startY));
            }

            SpawnBait();
            UpdateSpeedAndHUD();

            gameTimer.Start();
            clockTimer.Start();
            gameCanvas.Invalidate();
        }

        private void SpawnBait()
        {
            // Collect all empty cells so bait never spawns on the snake
            var freeCells = new List<Point>();
            for (int x = 0; x < Cols; x++)
            {
                for (int y = 0; y < Rows; y++)
                {
                    var pt = new Point(x, y);
                    if (!_snake.Contains(pt))
                    {
                        freeCells.Add(pt);
                    }
                }
            }

            if (freeCells.Count > 0)
            {
                _bait = freeCells[_rng.Next(freeCells.Count)];
            }
        }

        private void UpdateSpeedAndHUD()
        {
            int length = _snake.Count;
            int interval;
            string level;

            if (length < 6) { interval = 160; level = "1x"; }
            else if (length < 10) { interval = 130; level = "1.2x"; }
            else if (length < 15) { interval = 105; level = "1.5x"; }
            else if (length < 22) { interval = 85; level = "1.8x"; }
            else { interval = 65; level = "MAX"; }

            gameTimer.Interval = interval;
            score_lbl.Text = $"SCORE: {_score}";
            high_lbl.Text = $"BEST: {_highScore}";
            speed_lbl.Text = $"SPEED: {level}";
            time_lbl.Text = $"TIME: {_elapsedSeconds}s";
        }

        private void gameTimer_Tick(object sender, EventArgs e)
        {
            if (_isGameOver || _isPaused) return;

            if (_inputQueue.Count > 0)
            {
                _currentDir = _inputQueue.Dequeue();
            }

            Point head = _snake[0];
            Point next = head;

            switch (_currentDir)
            {
                case Direction.Up: next.Y--; break;
                case Direction.Down: next.Y++; break;
                case Direction.Left: next.X--; break;
                case Direction.Right: next.X++; break;
            }

            // 1. Check Wall Collision
            bool hitWall = next.X < 0 || next.X >= Cols || next.Y < 0 || next.Y >= Rows;

            // 2. Check Self Collision (ignore tail tip because it moves out of the way unless eating)
            bool hitSelf = false;
            for (int i = 0; i < _snake.Count - 1; i++)
            {
                if (_snake[i] == next)
                {
                    hitSelf = true;
                    break;
                }
            }

            if (hitWall || hitSelf)
            {
                TriggerGameOver();
                return;
            }

            _snake.Insert(0, next);

            if (next == _bait)
            {
                _score += 10;
                if (_score > _highScore) _highScore = _score;
                SpawnBait();
            }
            else
            {
                _snake.RemoveAt(_snake.Count - 1);
            }

            UpdateSpeedAndHUD();
            gameCanvas.Invalidate();
        }

        private void TriggerGameOver()
        {
            _isGameOver = true;
            gameTimer.Stop();
            clockTimer.Stop();
            gameCanvas.Invalidate();
        }

        private void clockTimer_Tick(object sender, EventArgs e)
        {
            if (!_isGameOver && !_isPaused)
            {
                _elapsedSeconds++;
                time_lbl.Text = $"TIME: {_elapsedSeconds}s";
            }
        }

        private void Form1_KeyDown(object sender, KeyEventArgs e)
        {
            if (_isGameOver && (e.KeyCode == Keys.Enter || e.KeyCode == Keys.Space || e.KeyCode == Keys.R))
            {
                StartNewGame();
                return;
            }

            if (e.KeyCode == Keys.P && !_isGameOver)
            {
                _isPaused = !_isPaused;
                gameCanvas.Invalidate();
                return;
            }

            // Determine reference direction (last queued move, or current direction)
            Direction refDir = _inputQueue.Count > 0 ? _inputQueue.ToArray()[_inputQueue.Count - 1] : _currentDir;
            Direction? requested = null;

            switch (e.KeyCode)
            {
                case Keys.Up:
                case Keys.W:
                    if (refDir != Direction.Down && refDir != Direction.Up) requested = Direction.Up;
                    break;
                case Keys.Down:
                case Keys.S:
                    if (refDir != Direction.Up && refDir != Direction.Down) requested = Direction.Down;
                    break;
                case Keys.Left:
                case Keys.A:
                    if (refDir != Direction.Right && refDir != Direction.Left) requested = Direction.Left;
                    break;
                case Keys.Right:
                case Keys.D:
                    if (refDir != Direction.Left && refDir != Direction.Right) requested = Direction.Right;
                    break;
            }

            // Buffer up to 2 rapid inputs so fast turns work reliably
            if (requested.HasValue && _inputQueue.Count < 2)
            {
                _inputQueue.Enqueue(requested.Value);
            }
        }

        private void gameCanvas_Paint(object sender, PaintEventArgs e)
        {
            Graphics g = e.Graphics;
            g.SmoothingMode = SmoothingMode.AntiAlias;
            g.Clear(_bgColor);

            // 1. Draw subtle grid
            using (Pen gridPen = new Pen(_gridColor, 1))
            {
                for (int x = 0; x <= Cols; x++)
                    g.DrawLine(gridPen, x * CellSize, 0, x * CellSize, Rows * CellSize);
                for (int y = 0; y <= Rows; y++)
                    g.DrawLine(gridPen, 0, y * CellSize, Cols * CellSize, y * CellSize);
            }

            // 2. Draw Bait (Glowing Apple)
            Rectangle baitRect = new Rectangle(_bait.X * CellSize + 3, _bait.Y * CellSize + 3, CellSize - 6, CellSize - 6);
            using (SolidBrush glowBrush = new SolidBrush(Color.FromArgb(60, _baitColor)))
            using (SolidBrush baitBrush = new SolidBrush(_baitColor))
            {
                g.FillEllipse(glowBrush, _bait.X * CellSize, _bait.Y * CellSize, CellSize, CellSize);
                g.FillEllipse(baitBrush, baitRect);
            }

            // 3. Draw Snake
            for (int i = _snake.Count - 1; i >= 0; i--)
            {
                Point p = _snake[i];
                bool isHead = (i == 0);
                int pad = isHead ? 1 : 2;
                Rectangle rect = new Rectangle(p.X * CellSize + pad, p.Y * CellSize + pad, CellSize - pad * 2, CellSize - pad * 2);

                using (GraphicsPath path = CreateRoundedRect(rect, isHead ? 7 : 5))
                using (SolidBrush brush = new SolidBrush(isHead ? _headColor : _bodyColor))
                {
                    g.FillPath(brush, path);
                }

                if (isHead)
                {
                    DrawSnakeEyes(g, rect);
                }
            }

            // 4. Draw Overlay for Pause or Game Over
            if (_isPaused || _isGameOver)
            {
                using (SolidBrush overlay = new SolidBrush(Color.FromArgb(175, 15, 17, 22)))
                {
                    g.FillRectangle(overlay, gameCanvas.ClientRectangle);
                }

                string title = _isGameOver ? "GAME OVER" : "PAUSED";
                string subtitle = _isGameOver
                    ? $"Final Score: {_score}  |  Press SPACE or ENTER to Restart"
                    : "Press P to Resume";

                using (Font titleFont = new Font("Segoe UI", 22, FontStyle.Bold))
                using (Font subFont = new Font("Segoe UI", 10, FontStyle.Regular))
                using (StringFormat sf = new StringFormat { Alignment = StringAlignment.Center, LineAlignment = StringAlignment.Center })
                {
                    g.DrawString(title, titleFont, Brushes.White, new RectangleF(0, -20, gameCanvas.Width, gameCanvas.Height), sf);
                    g.DrawString(subtitle, subFont, Brushes.LightGray, new RectangleF(0, 22, gameCanvas.Width, gameCanvas.Height), sf);
                }
            }
        }

        private void DrawSnakeEyes(Graphics g, Rectangle headRect)
        {
            int eyeSize = 4;
            Point eye1, eye2;

            switch (_currentDir)
            {
                case Direction.Up:
                    eye1 = new Point(headRect.Left + 4, headRect.Top + 4);
                    eye2 = new Point(headRect.Right - 8, headRect.Top + 4);
                    break;
                case Direction.Down:
                    eye1 = new Point(headRect.Left + 4, headRect.Bottom - 8);
                    eye2 = new Point(headRect.Right - 8, headRect.Bottom - 8);
                    break;
                case Direction.Left:
                    eye1 = new Point(headRect.Left + 4, headRect.Top + 4);
                    eye2 = new Point(headRect.Left + 4, headRect.Bottom - 8);
                    break;
                default: // Right
                    eye1 = new Point(headRect.Right - 8, headRect.Top + 4);
                    eye2 = new Point(headRect.Right - 8, headRect.Bottom - 8);
                    break;
            }

            g.FillEllipse(Brushes.Black, eye1.X, eye1.Y, eyeSize, eyeSize);
            g.FillEllipse(Brushes.Black, eye2.X, eye2.Y, eyeSize, eyeSize);
        }

        private static GraphicsPath CreateRoundedRect(Rectangle bounds, int radius)
        {
            int diameter = radius * 2;
            GraphicsPath path = new GraphicsPath();
            path.AddArc(bounds.X, bounds.Y, diameter, diameter, 180, 90);
            path.AddArc(bounds.Right - diameter, bounds.Y, diameter, diameter, 270, 90);
            path.AddArc(bounds.Right - diameter, bounds.Bottom - diameter, diameter, diameter, 0, 90);
            path.AddArc(bounds.X, bounds.Bottom - diameter, diameter, diameter, 90, 90);
            path.CloseFigure();
            return path;
        }
    }
}