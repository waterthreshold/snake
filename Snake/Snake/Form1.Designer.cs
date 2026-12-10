namespace Snake
{
    partial class Form1
    {
        private System.ComponentModel.IContainer components = null;

        protected override void Dispose(bool disposing)
        {
            if (disposing && (components != null))
            {
                components.Dispose();
            }
            base.Dispose(disposing);
        }

        #region Windows Form Designer generated code

        private void InitializeComponent()
        {
            this.components = new System.ComponentModel.Container();
            System.ComponentModel.ComponentResourceManager resources = new System.ComponentModel.ComponentResourceManager(typeof(Form1));
            this.gameTimer = new System.Windows.Forms.Timer(this.components);
            this.clockTimer = new System.Windows.Forms.Timer(this.components);
            this.hudPanel = new System.Windows.Forms.Panel();
            this.score_lbl = new System.Windows.Forms.Label();
            this.high_lbl = new System.Windows.Forms.Label();
            this.time_lbl = new System.Windows.Forms.Label();
            this.speed_lbl = new System.Windows.Forms.Label();
            this.gameCanvas = new System.Windows.Forms.Panel();
            this.hudPanel.SuspendLayout();
            this.SuspendLayout();
            // 
            // gameTimer
            // 
            this.gameTimer.Interval = 160;
            this.gameTimer.Tick += new System.EventHandler(this.gameTimer_Tick);
            // 
            // clockTimer
            // 
            this.clockTimer.Interval = 1000;
            this.clockTimer.Tick += new System.EventHandler(this.clockTimer_Tick);
            // 
            // hudPanel
            // 
            this.hudPanel.BackColor = System.Drawing.Color.FromArgb(17, 19, 24);
            this.hudPanel.Controls.Add(this.score_lbl);
            this.hudPanel.Controls.Add(this.high_lbl);
            this.hudPanel.Controls.Add(this.time_lbl);
            this.hudPanel.Controls.Add(this.speed_lbl);
            this.hudPanel.Dock = System.Windows.Forms.DockStyle.Top;
            this.hudPanel.Location = new System.Drawing.Point(0, 0);
            this.hudPanel.Name = "hudPanel";
            this.hudPanel.Size = new System.Drawing.Size(744, 42);
            this.hudPanel.TabIndex = 0;
            // 
            // score_lbl
            // 
            this.score_lbl.AutoSize = true;
            this.score_lbl.Font = new System.Drawing.Font("Segoe UI", 10.5F, System.Drawing.FontStyle.Bold);
            this.score_lbl.ForeColor = System.Drawing.Color.FromArgb(52, 211, 153);
            this.score_lbl.Location = new System.Drawing.Point(16, 11);
            this.score_lbl.Name = "score_lbl";
            this.score_lbl.Size = new System.Drawing.Size(76, 19);
            this.score_lbl.Text = "SCORE: 0";
            // 
            // high_lbl
            // 
            this.high_lbl.AutoSize = true;
            this.high_lbl.Font = new System.Drawing.Font("Segoe UI", 10.5F, System.Drawing.FontStyle.Bold);
            this.high_lbl.ForeColor = System.Drawing.Color.FromArgb(251, 191, 36);
            this.high_lbl.Location = new System.Drawing.Point(190, 11);
            this.high_lbl.Name = "high_lbl";
            this.high_lbl.Size = new System.Drawing.Size(62, 19);
            this.high_lbl.Text = "BEST: 0";
            // 
            // time_lbl
            // 
            this.time_lbl.AutoSize = true;
            this.time_lbl.Font = new System.Drawing.Font("Segoe UI", 10.5F, System.Drawing.FontStyle.Bold);
            this.time_lbl.ForeColor = System.Drawing.Color.Gainsboro;
            this.time_lbl.Location = new System.Drawing.Point(375, 11);
            this.time_lbl.Name = "time_lbl";
            this.time_lbl.Size = new System.Drawing.Size(68, 19);
            this.time_lbl.Text = "TIME: 0s";
            // 
            // speed_lbl
            // 
            this.speed_lbl.AutoSize = true;
            this.speed_lbl.Font = new System.Drawing.Font("Segoe UI", 10.5F, System.Drawing.FontStyle.Bold);
            this.speed_lbl.ForeColor = System.Drawing.Color.FromArgb(96, 165, 250);
            this.speed_lbl.Location = new System.Drawing.Point(585, 11);
            this.speed_lbl.Name = "speed_lbl";
            this.speed_lbl.Size = new System.Drawing.Size(83, 19);
            this.speed_lbl.Text = "SPEED: 1x";
            // 
            // gameCanvas
            // 
            this.gameCanvas.Location = new System.Drawing.Point(12, 54);
            this.gameCanvas.Name = "gameCanvas";
            this.gameCanvas.Size = new System.Drawing.Size(721, 433);
            this.gameCanvas.TabIndex = 1;
            this.gameCanvas.Paint += new System.Windows.Forms.PaintEventHandler(this.gameCanvas_Paint);
            // 
            // Form1
            // 
            this.AutoScaleDimensions = new System.Drawing.SizeF(7F, 15F);
            this.AutoScaleMode = System.Windows.Forms.AutoScaleMode.Font;
            this.BackColor = System.Drawing.Color.FromArgb(17, 19, 24);
            this.ClientSize = new System.Drawing.Size(744, 499);
            this.Controls.Add(this.gameCanvas);
            this.Controls.Add(this.hudPanel);
            this.FormBorderStyle = System.Windows.Forms.FormBorderStyle.FixedSingle;
            this.Icon = ((System.Drawing.Icon)(resources.GetObject("$this.Icon")));
            this.MaximizeBox = false;
            this.Name = "Form1";
            this.StartPosition = System.Windows.Forms.FormStartPosition.CenterScreen;
            this.Text = "Snake";
            this.KeyDown += new System.Windows.Forms.KeyEventHandler(this.Form1_KeyDown);
            this.hudPanel.ResumeLayout(false);
            this.hudPanel.PerformLayout();
            this.ResumeLayout(false);
        }

        #endregion

        private System.Windows.Forms.Timer gameTimer;
        private System.Windows.Forms.Timer clockTimer;
        private System.Windows.Forms.Panel hudPanel;
        private System.Windows.Forms.Label score_lbl;
        private System.Windows.Forms.Label high_lbl;
        private System.Windows.Forms.Label time_lbl;
        private System.Windows.Forms.Label speed_lbl;
        private System.Windows.Forms.Panel gameCanvas;
    }
}