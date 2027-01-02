# a python step under systemd as /deploy/keep-running and /deploy/online say. usage: service.sh KDEPS
sudo install -m755 "$1" /usr/local/bin/kdeps; export KDEPS_YES=1 NO_COLOR=1; cd "$HOME"; rm -rf my-agent; kdeps new my-agent | tail -1; cd my-agent
kdeps add python analyze | head -2
printf 'actionId: analyze\nname: A\ncomponent:\n  name: python\n  with:\n    script: |\n      import sys\n      print(sys.executable)\n' > resources/analyze.yaml
sed -i "s/^    answer:/    py: get('analyze')\n    answer:/" resources/response.yaml
printf 'KDEPS_BIND_PORT=16395\nKDEPS_API_AUTH_TOKEN=tok\n' > .env; chmod 600 .env
curl -LsSf https://astral.sh/uv/install.sh | sh 2>&1 | tail -2; export PATH="$HOME/.local/bin:$PATH"; command -v uv
awk '/^## Linux: systemd/{s=1} s&&/^```bash/{b=1;next} b&&/^```/{exit} b' "$GITHUB_WORKSPACE/docs/v2/deploy/keep-running.md" > /tmp/unit.sh
ask() { for i in $(seq 60); do curl -sf localhost:16395/health >/dev/null && break; sleep .5; done; curl -s -X POST localhost:16395/api/v1/chat -H "Authorization: Bearer $1" -H 'Content-Type: application/json' -d '{"q":"hi"}' | cut -c1-500; echo; }
echo "##### unit of the page"; cat /tmp/unit.sh | grep -n PATH; bash /tmp/unit.sh; ask tok; sudo systemctl stop my-agent
echo "##### with PATH"; grep -q 'Environment="PATH' /tmp/unit.sh || sed -i 's|^WorkingDirectory=.*|&\nEnvironment="PATH=$PATH"|' /tmp/unit.sh; bash /tmp/unit.sh; grep PATH /etc/systemd/system/my-agent.service; ask tok; sudo systemctl disable --now my-agent
echo "##### online: uv for all users"; sudo rm -rf /opt/my-agent; sudo cp -r "$HOME/my-agent" /opt/; sudo rm /opt/my-agent/.env
sudo bash -c 'curl -LsSf https://astral.sh/uv/install.sh | env UV_INSTALL_DIR=/usr/local/bin sh' 2>&1 | tail -3; ls -l /usr/local/bin/uv
awk '/^## 4. Start the agent/{s=1} s&&/^```bash/{b=1;next} b&&/^```/{exit} b' "$GITHUB_WORKSPACE/docs/v2/deploy/online.md" > /tmp/on.sh; sudo bash /tmp/on.sh
ask "$(sudo sed -n 's/^KDEPS_API_AUTH_TOKEN=//p' /etc/my-agent.env)"; sudo journalctl -u my-agent -n 5 --no-pager | cut -c1-300
