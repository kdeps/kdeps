export NO_COLOR=1 KDEPS_API_AUTH_TOKEN=tok
t() { printf '\n##### %s\n' "$*"; }
# as a person with an account of their own
su_() { sudo -u newbie -H env PATH="$BIN:/usr/bin:/bin" NO_COLOR=1 KDEPS_API_AUTH_TOKEN=tok "$@"; }
setup() {
  sudo useradd -m newbie
  sudo mkdir -p /opt/stable /opt/main /home/newbie/p; sudo chmod 755 /home/newbie
  bash install.sh -b /tmp/stable 3.48.0 >/dev/null 2>&1; sudo cp /tmp/stable/kdeps /opt/stable/
  [ -f kdeps-main ] && sudo cp kdeps-main /opt/main/kdeps
  sudo chown newbie /home/newbie/p
  BIN=/opt/${VER:-main}; su_ kdeps version || su_ kdeps --version
}
new() { # DIR MODEL
  su_ bash -c "cd ~/p && kdeps new $1 >/dev/null 2>&1; cd $1 && kdeps model $2"; }
clean() { tr '\r' '\n' < "$1" | grep -vE '^ *$|^ *(curl|-H|-d)' | awk '/Downloading|Loading model|^\[#/ {last=$0; n++; if (n%25==1) print; next} {if(last!=""){print "(last) " last; last=""; n=0} print} END{if(last!="")print "(last) " last}' | cut -c1-700 | tail -n "${2:-45}"; }
start() { # DIR LOG [wrapper...]
  local d=$1 l=$2; shift 2; : > "$l"; chmod 666 "$l"
  ("$@" sudo -u newbie -H env PATH="$BIN:/usr/bin:/bin" NO_COLOR=1 KDEPS_API_AUTH_TOKEN=tok bash -c "cd ~/p/$d && exec env --default-signal=INT kdeps run --dev" >> "$l" 2>&1; echo "[kdeps ended: $?]" >> "$l") & }
stop() { sudo pkill -${1:-INT} -u newbie -f 'kdeps run' ; sleep 3; sudo pkill -KILL -u newbie; sleep 1; }
ready() { # LOG SECONDS
  for _ in $(seq "$2"); do grep -qE 'Server ready|kdeps ended' "$1" && return; sleep 1; done; echo "(not ready after $2 s)"; }
ask() { local s=$SECONDS; curl -sS -m "${2:-280}" -w ' [%{http_code}]\n' localhost:16395/api/v1/chat -H 'Authorization: Bearer tok' -H 'Content-Type: application/json' -d "{\"q\":\"$1\"}" 2>&1 | cut -c1-900; echo "(answer after $((SECONDS-s)) s)"; }
models() { sudo ls -la /home/newbie/.kdeps/models 2>&1 | tail -n +4; }
