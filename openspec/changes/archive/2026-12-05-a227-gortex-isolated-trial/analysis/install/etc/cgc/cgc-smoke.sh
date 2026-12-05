#!/bin/sh
# a227 v4 CGC smoke 단언(design D8 · W1 · W7 · X1 · X4). 반드시 cgc-sandbox.sh 안에서: cgc-sandbox.sh /usr/bin/sh $ISO/cgc/etc/cgc-smoke.sh </dev/null
# 각 줄 「ASSERT <이름> PASS|FAIL <근거>」, 끝 줄 「SMOKE VERDICT PASS|FAIL」. 첫 단언(문법)이 실패하면 거기서 멈춤(W1).
ISO=/home/daniel/a227-gortex; CG=$ISO/cgc
U=/home/daniel/.local/share/uv/tools/codegraphcontext
PY=$U/bin/python
C=$CG/home/.cache/tree-sitter-language-pack/v1.28.1
fail=0
ok()  { echo "ASSERT $1 PASS $2"; }
bad() { echo "ASSERT $1 FAIL $2"; fail=1; }

# 0 (맨 앞, W1 · X1) 오프라인 문법 로드 + 캐시 700
m=$(stat -c %a "$C"); [ "$m" = 700 ] && ok cache-mode-700 "stat -c %a $C = $m" || bad cache-mode-700 "stat -c %a $C = $m"
out=$("$PY" -I -c 'import tree_sitter_language_pack as t
t.get_language("go"); print("OK go")' 2>&1); rc=$?
echo "INFO get_language-go rc=$rc out=[$out]"
if [ $rc -eq 0 ] && [ "$out" = "OK go" ] && [ -f "$C/libs/libtree_sitter_go.so" ]; then
  ok offline-get_language-go "rc=0 · $(stat -c '%s %n' "$C/libs/libtree_sitter_go.so")"
else
  bad offline-get_language-go "rc=$rc libs=[$(ls "$C/libs" 2>&1 | tr '\n' ' ')]"
  case "$out" in *"Refusing to use cache directory"*) echo "INFO X1: 권한 거절 — 허용 수리는 래퍼 밖 chmod 700 \$C 하나뿐";; esac
  echo "SMOKE VERDICT FAIL (W1: 문법 로드 실패 — 여기서 멈춤)"; exit 1
fi
echo "INFO cache-tree $(find "$C" -printf '%M %s %P\n' | tr '\n' ';')"

# 1 네트워크 — IP 리터럴(V2)
out=$(curl -sS -m 5 -o /dev/null -w '%{http_code}' http://1.1.1.1/ 2>&1); rc=$?
[ $rc -ne 0 ] && ok net-ip-literal-http "curl http://1.1.1.1 rc=$rc [$out]" || bad net-ip-literal-http "curl rc=$rc [$out]"
out=$("$PY" -I -c 'import socket
s=socket.socket(); s.settimeout(5)
try:
    s.connect(("1.1.1.1",443)); print("CONNECTED")
except OSError as e:
    print("ERR", e.errno, e.strerror)' 2>&1)
case "$out" in CONNECTED*) bad net-ip-literal-443 "$out";; *) ok net-ip-literal-443 "$out";; esac
echo "INFO ip-link $(tail -n +3 /proc/net/dev | cut -d: -f1 | tr -d ' ' | tr '\n' ',')"

# 2 소켓(V2 · v3 notes 6 — xdev 판과 /proc 만 뺀 전체 판)
n1=$(find / -xdev -printf '%Y %p\n' 2>/dev/null | grep -c '^s ')
n2=$(find / -path /proc -prune -o -printf '%Y %p\n' 2>/dev/null | grep -c '^s ')
[ "$n1" -eq 0 ] && [ "$n2" -eq 0 ] && ok sockets "xdev=$n1 all=$n2" || bad sockets "xdev=$n1 all=$n2"

# 3 상속 fd(래퍼 머리 검사와 별개로 다시 적음)
/usr/bin/sh -c "ls /proc/\$PPID/fd > /tmp/.a227-fd2"; fds=$(tr '\n' ' ' < /tmp/.a227-fd2)
socks=$(for f in /proc/$$/fd/*; do readlink "$f"; done 2>/dev/null | grep -c '^socket:')
[ "$socks" -eq 0 ] && ok fd-no-socket "fds=[$fds] socket=$socks" || bad fd-no-socket "fds=[$fds] socket=$socks"

# 4 docker 소켓 경로 부재 확인(바인드 안 함 — 요청이 나갈 소켓이 없음)
for p in /var/run/docker.sock /run/docker.sock; do
  [ -e "$p" ] && bad "docker-sock-absent:$p" "exists" || ok "docker-sock-absent:$p" "absent"
done

# 5 PID 공간
n=$(ls /proc | grep -c '^[0-9]')
[ "$n" -le 10 ] && ok pid-count "numeric /proc entries=$n" || bad pid-count "numeric /proc entries=$n"

# 6 구조 단언(W7 1차 증거): 진짜 공유 영역 · 호스트 캐시 부재, HOME 내용
for p in /home/daniel/.codegraphcontext /home/daniel/.cache /home/daniel/.local/bin /home/daniel/.config /run/user; do
  [ -e "$p" ] && bad "absent:$p" "exists" || ok "absent:$p" "test ! -e"
done
echo "INFO home-daniel-entries $(ls -A /home/daniel | tr '\n' ' ')"
echo "INFO HOME=$HOME ls -la:"; ls -la "$HOME" | sed 's/^/INFO   /'
h=$(ls -A "$HOME" | tr '\n' ' ')
[ "$h" = ".cache " ] && ok home-only-x1-cache "HOME 항목=[$h] (X1 문법 캐시 사본만)" || bad home-only-x1-cache "HOME 항목=[$h]"
[ -e "$HOME/.codegraphcontext" ] && bad home-no-cgc-dir "exists" || ok home-no-cgc-dir "absent before cgc run"
c=$(ls -A "$CG/cwd" | wc -l); [ "$c" -eq 0 ] && ok cwd-empty "$(pwd) entries=$c" || bad cwd-empty "entries=$c"

# 7 읽기 전용이어야 하는 곳에 쓰기 실패 · 쓰기 가능해야 하는 곳 대조
for t in "$CG/etc/.a227-w" /.a227-w /home/daniel/.a227-w /usr/.a227-w "$U/.a227-w" /home/daniel/.local/share/uv/python/cpython-3.14.5-linux-x86_64-gnu/.a227-w "$ISO/.a227-w" "$ISO/answers/.a227-w"; do
  if ( : > "$t" ) 2>/tmp/.a227-err; then bad "ro-write:$t" "write succeeded"; rm -f "$t"; else ok "ro-write:$t" "$(sed 's/.*: //' /tmp/.a227-err)"; fi
done
for t in /tmp/.a227-rw "$CG/db/.a227-rw" "$CG/log/.a227-rw"; do
  if ( : > "$t" ) 2>/dev/null; then ok "rw-expected:$t" "write ok"; rm -f "$t"; else bad "rw-expected:$t" "write failed"; fi
done

# 8 env · python 사슬 · 사본
echo "INFO env:"; env | LC_ALL=C sort | sed 's/^/INFO   /'
for v in CGC_LOAD_PROJECT_ENV TREE_SITTER_LANGUAGE_PACK_CACHE_DIR KUZUDB_PATH; do
  env | grep -q "^$v=" && bad "env-unset:$v" "set" || ok "env-unset:$v" "unset"
done
echo "INFO python-chain $(readlink "$U/bin/python") -> $(readlink -f "$U/bin/python")"
n=$(find "$CG/snap/TossOS" -name .env | wc -l); [ "$n" -eq 0 ] && ok snapshot-no-dotenv "find -name .env = $n" || bad snapshot-no-dotenv "find -name .env = $n"
echo "INFO snapshot env-like names: $(find "$CG/snap/TossOS" \( -name '.env*' -o -name '*.env' \) -printf '%P ' )"
[ -e "$CG/db/kuzudb" ] && bad db-absent-before "exists" || ok db-absent-before "$CG/db/kuzudb 없음(새 DB)"

# 9 cgc 판 · 하위 명령 도움말(원문 기록 — 래퍼 안에서만 실행)
out=$(cgc --version 2>&1); rc=$?; echo "INFO cgc --version rc=$rc:"; echo "$out" | sed 's/^/INFO   /'
echo "INFO cgc index --help:"; COLUMNS=160 cgc index --help 2>&1 | sed 's/^/INFO   /'
echo "INFO HOME after --version/--help: $(find "$HOME" -path "$C" -prune -o -printf '%P ' )"

[ $fail -eq 0 ] && echo "SMOKE VERDICT PASS" || echo "SMOKE VERDICT FAIL"
