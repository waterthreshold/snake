import javax.swing.JFrame;
import javax.swing.SwingUtilities;

public class snake {

    public static void main(String[] args) {
        SwingUtilities.invokeLater(() -> {
            JFrame mainFrame = new JFrame("Gluttonous snake");
            snakePanel play = new snakePanel();

            mainFrame.setDefaultCloseOperation(JFrame.EXIT_ON_CLOSE);
            mainFrame.setResizable(false);
            mainFrame.add(play);
            mainFrame.pack();
            mainFrame.setLocationRelativeTo(null);
            mainFrame.setVisible(true);

            play.start();
        });
    }
}