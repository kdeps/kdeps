# the two agents with a stand-in model and a real mail server (GreenMail), on macOS and Windows
set -x; export HERE=$PWD/tests/e2e/promises-tmp KDEPS_LLM_OVERRIDE_URL=http://127.0.0.1:9911/v1; PY=python3; case "$(uname -s)" in MINGW*|MSYS*) PY=python;; esac; $PY --version
cd $HERE; curl -sSLO https://repo1.maven.org/maven2/com/icegreen/greenmail-standalone/2.1.2/greenmail-standalone-2.1.2.jar
java -Dgreenmail.setup.test.all -Dgreenmail.auth.disabled -Dgreenmail.hostname=127.0.0.1 -Djava.net.preferIPv4Stack=true -jar greenmail-standalone-2.1.2.jar >gm.log 2>&1 &
echo Bills > reply.txt; $PY standin.py & sleep 20; tail -5 gm.log; $PY seed.py || { sleep 15; $PY seed.py; }
cp -r ../../../examples/sort-email my-email; cd my-email
printf 'EMAIL_ADDRESS=me@example.com\nEMAIL_PASSWORD=none\nIMAP_HOST=127.0.0.1\nIMAP_PORT=3143\n' > .env
kdeps run --tick inbox 2>&1 | tail -5; $PY ../folders.py | head -3; kdeps test | tail -4
cd ..; echo '{"number": 1, "answer": "Up to 210 euros."}' > reply.txt; cp -r ../../../examples/ask-documents my-documents; cd my-documents; mkdir docs/sub; cp ../own/faq.docx docs/sub
kdeps run --dev > ../ad.log 2>&1 & sleep 15; curl -s localhost:16409/ask -H 'content-type: application/json' -d '{"q":"What may a hotel cost in Paris?"}'; curl -s localhost:16409/ask -H 'content-type: application/json' -d '{"q":"How do I stop the server?"}'; rm docs/travel-policy.pdf; curl -s localhost:16409/ask -H 'content-type: application/json' -d '{"q":"What may a hotel cost in Paris?"}'; tail -5 ../ad.log
exit 0
