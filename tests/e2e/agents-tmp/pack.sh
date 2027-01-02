# pack.sh NAME: a package of kdeps/packages, its README typed from start to end
N=$1; HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$PWD; . $HERE/lib.sh
export KDEPS_API_AUTH_TOKEN=dev-token
kdeps install $N; W=$HOME
case $N in
autoresearch-agent) cp -r ~/.kdeps/agents/$N/example $HOME/my-experiment; W=$HOME/my-experiment; curl -LsSf https://astral.sh/uv/install.sh | sh 2>&1 | tail -1;;
skill-agent) mkdir -p ~/src; W=~/src/my-project; git init -q -b main $W; cd $W; git config user.email a@b.c; git config user.name a; printf 'def total(items):\n    return sum(i["price"] for i in items)\n' > shop.py; printf '# Standards\nEvery function has a docstring. Never use a bare except.\n' > CONTRIBUTING.md; git add .; git commit -qm one; git checkout -qb discount; printf 'def total(items):\n    return sum(i["price"] for i in items)\n\ndef discount(items, pct):\n    try:\n        return total(items) * pct / 100\n    except:\n        return 0\n' > shop.py; git commit -qam "Add a discount: the function returns the total price minus the percentage";;
persona-agent) cp ~/.kdeps/agents/$N/example/survey.csv $HOME/;;
esac
cd $W; start $HOME/l1 kdeps run $N
python3 $HERE/readme.py $N $W
mem; echo; tail -8 $HOME/l1 | cut -c1-300; pkill kdeps; exit 0
