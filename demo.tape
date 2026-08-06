# Render with https://github.com/charmbracelet/vhs:  vhs demo.tape
# Assumes a Grafana on :3000 with a dashboard using holt_winters and a
# prometheus deployment manifest in ./deploy.yaml.
Output demo.gif
Set FontSize 15
Set Width 1200
Set Height 720
Set Theme "Catppuccin Mocha"

Type "bumpguard check prometheus --current v2.53.1 --grafana-url http://localhost:3000 --manifest deploy.yaml"
Sleep 1s
Enter
Sleep 8s
