@echo off
chcp 65001 >nul
setlocal EnableExtensions
rem Publica no GitHub tudo o que mudou: git add, commit e push.
rem Uso: clique duas vezes, ou rode  publicar.bat "feat: minha mudança"
rem Os segredos (.env, certificados, chaves) ficam de fora pelo .gitignore e pelo Husky.

cd /d "%~dp0"
set "REPO=https://github.com/123JChaves/viex_app.git"

where git >nul 2>&1 || (echo Git não encontrado. Instale em https://git-scm.com & goto :fim)

rem Mensagem do commit: vem do parâmetro ou é perguntada
set "MSG=%~1"
if "%MSG%"=="" set /p "MSG=Descreva a mudança: "
if "%MSG%"=="" (echo Nada publicado: a mensagem ficou vazia. & goto :fim)

rem O projeto exige o padrão "tipo: descrição". Sem tipo, usa "chore:".
echo %MSG%| findstr /R /B /C:"feat[(:!]" /C:"fix[(:!]" /C:"docs[(:!]" /C:"style[(:!]" /C:"refactor[(:!]" /C:"test[(:!]" /C:"chore[(:!]" /C:"perf[(:!]" /C:"ci[(:!]" /C:"build[(:!]" /C:"revert[(:!]" >nul || set "MSG=chore: %MSG%"

rem Liga ao GitHub na primeira vez
git remote get-url origin >nul 2>&1 || git remote add origin %REPO%

for /f "delims=" %%b in ('git branch --show-current') do set "BRANCH=%%b"
if "%BRANCH%"=="" set "BRANCH=main"

git add -A
git diff --cached --quiet && (echo Nada novo para publicar. & goto :push)

echo.
echo Arquivos que vão para o GitHub:
git diff --cached --name-only
echo.

git commit -m "%MSG%"
if errorlevel 1 (echo. & echo Commit barrado. Veja a mensagem acima. & goto :fim)

:push
git push -u origin %BRANCH%
if errorlevel 1 (echo. & echo Não consegui enviar ao GitHub. Veja a mensagem acima. & goto :fim)
echo.
echo Publicado na branch %BRANCH%.

:fim
echo.
pause
endlocal
