import java.awt.Dimension;
import java.awt.Graphics;
import java.awt.Point;
import java.awt.event.ActionEvent;
import java.awt.event.ActionListener;
import java.awt.event.KeyEvent;
import java.awt.event.KeyListener;
import java.util.ArrayList;
import java.util.List;
import java.util.Random;

import javax.swing.JPanel;
import javax.swing.Timer;

public class snakePanel extends JPanel {
    private static final int COLS = 20;
    private static final int ROWS = 15;
    private static final int CELL_SIZE = 12;
    private static final int INITIAL_DELAY_MS = 300;
    private static final int MIN_DELAY_MS = 40;

    private final int[][] map = new int[COLS][ROWS];
    private final Random random = new Random();

    private int p_x = -1, p_y = -1;
    private int r_x = -1, r_y = -1;
    private int direction = 2;
    private int dir_temp = 2;
    private int x = 12, y = 7;
    private int length = 5;
    private int sequence = 0;
    private int rcount = 30;
    private boolean gameover = false;
    private boolean victory = false;
    private int score = 0;

    private final Action actionHandler = new Action();
    private final Timer timer = new Timer(INITIAL_DELAY_MS, actionHandler);

    public snakePanel() {
        setPreferredSize(new Dimension(COLS * CELL_SIZE + 8, (ROWS + 2) * CELL_SIZE + 6));
        setFocusable(true);
        addKeyListener(actionHandler);
    }

    private void reset() {
        for (int i = 0; i < COLS; i++) {
            for (int j = 0; j < ROWS; j++) {
                map[i][j] = 0;
            }
        }
        p_x = -1;
        p_y = -1;
        r_x = -1;
        r_y = -1;
        direction = 2;
        dir_temp = 2;
        x = 12;
        y = 7;
        length = 5;
        sequence = 0;
        score = 0;
        gameover = false;
        victory = false;
        timer.setDelay(INITIAL_DELAY_MS);
        rcount = 30;
    }

    public void start() {
        timer.stop();
        reset();

        for (int i = length; i > 0; i--) {
            map[x + i - length][y] = i;
        }
        if (!spawnPointItem()) {
            victory = true;
            gameover = true;
            repaint();
            return;
        }

        requestFocusInWindow();
        timer.start();
        repaint();
    }

    private List<Point> getEmptyCells(int excludeX, int excludeY) {
        List<Point> empty = new ArrayList<>();
        for (int i = 0; i < COLS; i++) {
            for (int j = 0; j < ROWS; j++) {
                if (map[i][j] == 0
                        && !(i == excludeX && j == excludeY)
                        && !(i == p_x && j == p_y)
                        && !(i == r_x && j == r_y)) {
                    empty.add(new Point(i, j));
                }
            }
        }
        return empty;
    }

    private boolean spawnPointItem() {
        List<Point> empty = getEmptyCells(x, y);
        if (empty.isEmpty()) {
            return false;
        }
        Point chosen = empty.get(random.nextInt(empty.size()));
        p_x = chosen.x;
        p_y = chosen.y;
        return true;
    }

    private void toggleResetItem() {
        if (r_x == -1 && r_y == -1) {
            List<Point> empty = getEmptyCells(x, y);
            if (!empty.isEmpty()) {
                Point chosen = empty.get(random.nextInt(empty.size()));
                r_x = chosen.x;
                r_y = chosen.y;
            }
        } else {
            r_x = -1;
            r_y = -1;
        }
        rcount = random.nextInt(21) + 20; // 20..40 ticks
    }

    private void move() {
        if (gameover) {
            return;
        }

        direction = dir_temp;
        switch (direction) {
            case 0:
                if (x == 0) {
                    gameover = true;
                } else {
                    x--;
                }
                break;
            case 1:
                if (y == ROWS - 1) {
                    gameover = true;
                } else {
                    y++;
                }
                break;
            case 2:
                if (x == COLS - 1) {
                    gameover = true;
                } else {
                    x++;
                }
                break;
            case 3:
                if (y == 0) {
                    gameover = true;
                } else {
                    y--;
                }
                break;
            default:
                break;
        }

        if (gameover) {
            timer.stop();
            repaint();
            return;
        }

        if (x == r_x && y == r_y) {
            timer.setDelay(INITIAL_DELAY_MS);
            sequence = 0;
            r_x = -1;
            r_y = -1;
            rcount = random.nextInt(21) + 20;
        }

        boolean atePoint = (x == p_x && y == p_y);
        if (atePoint) {
            length++;
            sequence++;
            score += sequence;
            int nextDelay = Math.max(MIN_DELAY_MS, (int) (timer.getDelay() * 0.95238));
            timer.setDelay(nextDelay);
        } else {
            for (int i = 0; i < COLS; i++) {
                for (int j = 0; j < ROWS; j++) {
                    if (map[i][j] > 0) {
                        map[i][j]--;
                    }
                }
            }
        }

        if (map[x][y] > 0) {
            gameover = true;
            timer.stop();
            repaint();
            return;
        }

        map[x][y] = length;

        if (atePoint) {
            p_x = -1;
            p_y = -1;
            if (!spawnPointItem()) {
                victory = true;
                gameover = true;
                timer.stop();
                repaint();
                return;
            }
        }

        rcount--;
        if (rcount <= 0) {
            toggleResetItem();
        }

        repaint();
    }

    @Override
    protected void paintComponent(Graphics g) {
        super.paintComponent(g);
        g.drawRect(2, 2, COLS * CELL_SIZE + 2, ROWS * CELL_SIZE + 2);

        if (!gameover) {
            for (int i = 0; i < COLS; i++) {
                for (int j = 0; j < ROWS; j++) {
                    if (map[i][j] > 0) {
                        g.drawOval(i * CELL_SIZE + 4, j * CELL_SIZE + 4, 10, 10);
                    }
                }
            }
            if (p_x >= 0 && p_y >= 0) {
                g.drawRect(p_x * CELL_SIZE + 4, p_y * CELL_SIZE + 4, 10, 10);
            }
            if (r_x >= 0 && r_y >= 0) {
                g.drawLine(r_x * CELL_SIZE + 10, r_y * CELL_SIZE + 4, r_x * CELL_SIZE + 16, r_y * CELL_SIZE + 10);
                g.drawLine(r_x * CELL_SIZE + 16, r_y * CELL_SIZE + 10, r_x * CELL_SIZE + 10, r_y * CELL_SIZE + 16);
                g.drawLine(r_x * CELL_SIZE + 10, r_y * CELL_SIZE + 16, r_x * CELL_SIZE + 4, r_y * CELL_SIZE + 10);
                g.drawLine(r_x * CELL_SIZE + 4, r_y * CELL_SIZE + 10, r_x * CELL_SIZE + 10, r_y * CELL_SIZE + 4);
            }

            int delay = Math.max(1, timer.getDelay());
            int speedPct = (int) ((double) INITIAL_DELAY_MS / delay * 100);
            g.drawString("length:" + length, 5, 16 * CELL_SIZE + 5);
            g.drawString("score:" + score, 6 * CELL_SIZE + 5, 16 * CELL_SIZE + 5);
            g.drawString("speed:" + speedPct + "%", 12 * CELL_SIZE + 5, 16 * CELL_SIZE + 5);
        } else {
            g.drawString(victory ? "YOU WIN!" : "GAME OVER", 7 * CELL_SIZE, 6 * CELL_SIZE);
            g.drawString("your score is " + score, 6 * CELL_SIZE + 6, 8 * CELL_SIZE);
            g.drawString("press F2 to restart", 6 * CELL_SIZE, 10 * CELL_SIZE);
        }
    }

    private class Action implements KeyListener, ActionListener {
        @Override
        public void actionPerformed(ActionEvent e) {
            move();
        }

        @Override
        public void keyTyped(KeyEvent e) {
        }

        @Override
        public void keyPressed(KeyEvent e) {
            switch (e.getKeyCode()) {
                case KeyEvent.VK_LEFT:
                    if (direction != 2) {
                        dir_temp = 0;
                    }
                    break;
                case KeyEvent.VK_DOWN:
                    if (direction != 3) {
                        dir_temp = 1;
                    }
                    break;
                case KeyEvent.VK_RIGHT:
                    if (direction != 0) {
                        dir_temp = 2;
                    }
                    break;
                case KeyEvent.VK_UP:
                    if (direction != 1) {
                        dir_temp = 3;
                    }
                    break;
                case KeyEvent.VK_F2:
                    start();
                    break;
                default:
                    break;
            }
        }

        @Override
        public void keyReleased(KeyEvent e) {
        }
    }
}