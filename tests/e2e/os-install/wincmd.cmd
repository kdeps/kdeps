@echo off
rem The main commands in cmd.exe.
echo ===== version and doctor
kdeps --version
kdeps doctor
echo [exit %ERRORLEVEL%]
cd /d %RUNNER_TEMP%
echo ===== new
kdeps new cmd-agent
echo [exit %ERRORLEVEL%]
cd cmd-agent
echo ===== validate and test
kdeps validate
echo [exit %ERRORLEVEL%]
kdeps test
echo [exit %ERRORLEVEL%]
echo ===== run --dev
start /b "" kdeps run --dev > run.log 2>&1
set /a n=0
:wait
findstr /c:"Server ready" run.log >nul 2>&1 && goto up
set /a n+=1
if %n% geq 120 goto up
ping -n 2 127.0.0.1 >nul
goto wait
:up
echo waited %n% s
type run.log
echo ===== the token
for /f %%t in ('kdeps config --token') do set TOKEN=%%t
echo token length check: %TOKEN:~0,4%...
echo ===== curl with double quotes (the cmd form)
curl -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer %TOKEN%" -H "Content-Type: application/json" -d "{\"q\":\"Hello!\"}"
echo.
echo [exit %ERRORLEVEL%]
echo ===== curl as on a bash page (single quotes)
curl -s -X POST http://localhost:16395/api/v1/chat -H "Authorization: Bearer %TOKEN%" -H "Content-Type: application/json" -d '{"q":"Hello!"}'
echo.
echo [exit %ERRORLEVEL%]
echo ===== a variable for one command
set KDEPS_BIND_PORT=16399
kdeps run --plan
echo [exit %ERRORLEVEL%]
echo ===== add and model
kdeps add http_request fetch
echo [exit %ERRORLEVEL%]
kdeps model
echo [exit %ERRORLEVEL%]
taskkill /f /im kdeps.exe >nul 2>&1
exit /b 0
