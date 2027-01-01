#!/usr/bin/env bash
# A model download that stops: cut.sh KIND(reset|drop|back|ctrlc|kill) ARIA(yes|no)
. tests/e2e/leftover/lib.sh; KIND=$1; setup
if [ "$2" = no ]; then sudo mv "$(command -v aria2c)" /root/aria2c 2>/dev/null; else command -v aria2c || sudo apt-get install -y aria2 >/dev/null; fi
block() { sudo iptables -I OUTPUT -p tcp --dport 443 -m owner --uid-owner newbie -j "$@"; }
unblock() { sudo iptables -F OUTPUT; }
new a llama3.2
t "$VER $KIND aria=$2: first run"; L=/tmp/1.log; start a $L
M=/home/newbie/.kdeps/models
for _ in $(seq 300); do s=$(sudo du -cm $M 2>/dev/null | tail -1 | cut -f1); [ "${s:-0}" -gt 250 ] && break; sleep .2; done
echo "cut at $s MB"
case $KIND in
  reset) block REJECT --reject-with tcp-reset;;
  drop) block DROP;;
  back) block REJECT --reject-with tcp-reset; sleep 8; unblock;;
  ctrlc) sudo pkill -INT -u newbie -x kdeps;;
  kill) sudo pkill -KILL -u newbie;;
esac
ready $L 200; clean $L; models
if [ "$KIND" = reset ] || [ "$KIND" = drop ]; then
  t "a request while there is no connection"; ask hello 150
  t "the connection is back: a request"; unblock; tail -c 0 $L; ask hello 200; clean $L 14; models
fi
stop; t "second run"; L=/tmp/2.log; start a $L; ready $L 150; clean $L; ask "What is the capital of France?" 100; models; stop
