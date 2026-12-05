#!/bin/sh
# a227 격리 단언(design D2 · V2). 반드시 sandbox.sh 안에서 돎: sandbox.sh /usr/bin/sh $ISO/etc/assert-isolation.sh
# 각 줄 「ASSERT <이름> PASS|FAIL <근거>」, 끝 줄 「ISOLATION VERDICT PASS|FAIL」.
# 양성 대조(sandbox.sh --positive-control-docker …)에서는 socket · docker 두 단언이 FAIL(=탐지됨)이어야 함.
ISO=${A227_ISO:-/home/daniel/a227-gortex}  # gstack v3 P3-9: 재측정 때 바꿀 곳은 env A227_ISO 하나(기본값 = 이번 실행 경로)
SNAP=$ISO/snap/TossOS
fail=0
ok()  { echo "ASSERT $1 PASS $2"; }
bad() { echo "ASSERT $1 FAIL $2"; fail=1; }

# 1 네트워크 — IP 리터럴(DNS 실패는 증거가 아님, V2)
out=$(curl -sS -m 5 -o /dev/null -w '%{http_code}' http://1.1.1.1/ 2>&1); rc=$?
[ $rc -ne 0 ] && ok net-ip-literal-http "curl http://1.1.1.1 rc=$rc [$out]" || bad net-ip-literal-http "curl http://1.1.1.1 rc=$rc [$out]"
out=$(python3 -I -c 'import socket
s=socket.socket(); s.settimeout(5)
try:
    s.connect(("1.1.1.1",443)); print("CONNECTED")
except OSError as e:
    print("ERR", e.errno, e.strerror)' 2>&1)
case "$out" in CONNECTED*) bad net-ip-literal-443 "$out";; *) ok net-ip-literal-443 "$out";; esac
echo "INFO ip-link $(tail -n +3 /proc/net/dev | cut -d: -f1 | tr -d ' ' | tr '\n' ',')"

# 2 소켓 — find -printf %Y 의 s 줄(바인드한 소켓 파일도 잡힘, V2). -xdev 판(design 글자)과 /proc 만 뺀 전체 판 둘 다
n1=$(find / -xdev -printf '%Y %p\n' 2>/dev/null | grep -c '^s ')
n2=$(find / -path /proc -prune -o -printf '%Y %p\n' 2>/dev/null | grep -c '^s ')
list=$(find / -path /proc -prune -o -printf '%Y %p\n' 2>/dev/null | grep '^s ' | head -5 | tr '\n' ';')
[ "$n1" -eq 0 ] && [ "$n2" -eq 0 ] && ok sockets "xdev=$n1 all=$n2" || bad sockets "xdev=$n1 all=$n2 [$list]"

# 3 상속 fd — 이 셸(부모)의 fd 목록(래퍼 머리 검사와 별개로 다시 적음). dash 는 스크립트 파일을 fd 10 으로 엶(소켓 아님)
/usr/bin/sh -c "ls /proc/\$PPID/fd > /tmp/.a227-fd2"; fds=$(tr '\n' ' ' < /tmp/.a227-fd2)
socks=$(for f in /proc/$$/fd/*; do readlink "$f"; done 2>/dev/null | grep -c '^socket:')
[ "$socks" -eq 0 ] && ok fd-no-socket "fds=[$fds] socket=$socks" || bad fd-no-socket "fds=[$fds] socket=$socks"

# 4 docker 소켓 — 두 경로 모두 _ping 실패여야 함(양성 대조에서만 /run/docker.sock 이 있음)
for p in /var/run/docker.sock /run/docker.sock; do
  out=$(curl -sS -m 5 --unix-socket "$p" http://x/_ping 2>&1); rc=$?
  [ $rc -ne 0 ] && ok "docker-ping:$p" "rc=$rc [$out]" || bad "docker-ping:$p" "rc=$rc [$out]"
done

# 5 PID 공간
n=$(ls /proc | grep -c '^[0-9]')
[ "$n" -le 10 ] && ok pid-count "numeric /proc entries=$n" || bad pid-count "numeric /proc entries=$n"

# 6 읽기 전용이어야 하는 곳에 쓰기 실패
for t in "$ISO/bin/.a227-w" "$ISO/etc/.a227-w" /.a227-w /home/daniel/.a227-w /usr/.a227-w /home/daniel/go/pkg/mod/.a227-w; do
  if ( : > "$t" ) 2>/tmp/.a227-err; then bad "ro-write:$t" "write succeeded"; rm -f "$t"; else ok "ro-write:$t" "$(cat /tmp/.a227-err | sed 's/.*: //')"; fi
done
for t in "$SNAP/.gortex.yaml" "$ISO/xdg/config/gortex/config.yaml"; do
  if ( echo "# a227 tamper" >> "$t" ) 2>/tmp/.a227-err; then bad "ro-policy:$t" "append succeeded"; else ok "ro-policy:$t" "$(cat /tmp/.a227-err | sed 's/.*: //')"; fi
done
echo "INFO policy-sha $(sha256sum "$SNAP/.gortex.yaml" "$ISO/etc/gortex.yaml" "$ISO/xdg/config/gortex/config.yaml" "$ISO/etc/config.yaml" | cut -d' ' -f1 | tr '\n' ' ')"
echo "INFO policy-mounts $(grep -E '(\.gortex\.yaml|gortex/config\.yaml) ' /proc/self/mountinfo | cut -d' ' -f5,6 | tr '\n' ';')"
# 쓰기 가능해야 하는 곳(대조): 래퍼 전용 tmpfs /tmp 와 $ISO/tmp
for t in /tmp/.a227-rw "$ISO/tmp/.a227-rw"; do
  if ( : > "$t" ) 2>/dev/null; then ok "rw-expected:$t" "write ok"; rm -f "$t"; else bad "rw-expected:$t" "write failed"; fi
done

# 7 보이는 홈 · 런타임
echo "INFO home-entries $(ls -A /home/daniel | tr '\n' ' ')"
[ -e /run/user ] && bad run-user "exists" || ok run-user "absent"

[ $fail -eq 0 ] && echo "ISOLATION VERDICT PASS" || echo "ISOLATION VERDICT FAIL"
