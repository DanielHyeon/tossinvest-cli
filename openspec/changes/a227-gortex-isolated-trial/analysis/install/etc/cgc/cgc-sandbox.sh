#!/bin/bash
# a227 v4 CGC 격리 래퍼(design D8 · W4 · W7 · X1 · X4 · X9 — v3 sandbox.sh(D1 · V2 · V6) 골격 재사용).
#  - bwrap --unshare-all(net · pid · ipc · uts · cgroup · user) · --new-session · --die-with-parent, 끝에 --remount-ro /(V6)
#  - 읽기 전용: /usr(+ /bin /lib /lib64 /sbin 심링크) · /etc 최소 4 파일 · cgc venv · uv python 3.14.5 실제 경로 · $ISO/cgc/etc
#    + W7: python 중간 심링크 cpython-3.14-… → cpython-3.14.5-… 를 --symlink 로 재현(없으면 rc 127, 리뷰 실측)
#  - 쓰기 가능: $ISO/cgc/{home,db,snap,cwd,log} 만. /tmp · /run 은 래퍼 전용 tmpfs
#  - 진짜 ~/.codegraphcontext · ~/.cache · ~/.local/bin · 그 밖의 $HOME 은 바인드하지 않음(보이지 않음)
#  - env -i 후 design D8 · W4 목록만: HOME · PATH · LANG · DEFAULT_DATABASE · CGC_RUNTIME_DB_TYPE · SCIP_INDEXER ·
#    CGC_RUNTIME_DB_PATH(HOME 밖) · ENABLE_AUTO_WATCH · CGC_IGNORE_PROJECT_ENV · CGC_EMBEDDED_BUFFER_POOL_MB · GIT_CEILING_DIRECTORIES ·
#    GIT_CONFIG_NOSYSTEM · GIT_CONFIG_GLOBAL. CGC_LOAD_PROJECT_ENV · TREE_SITTER_LANGUAGE_PACK_CACHE_DIR 는 넣지 않음(X1).
#  - cwd 는 빈 디렉터리 $ISO/cgc/cwd(W4 — _load_credentials 가 cwd 의 mcp.json 을 읽음)
#  - 안쪽 첫 명령이 상속 fd 가 0 1 2 뿐이고 소켓이 아닌지 확인(V2 · v3 notes 5). 호출 때 </dev/null.
# 사용: cgc-sandbox.sh <명령> [인자…]. 버퍼 풀은 A227_CGC_POOL_MB(기본 2048; X9 에 따라 4096 은 한 번만 허용).
# Manager Y2: A227_CGC_POOL_MB=default 면 CGC_EMBEDDED_BUFFER_POOL_MB 를 env 에 넣지 않음(cgc 기본 = min(4GiB, max(256MiB, MemAvailable/2))).
set -euo pipefail
ISO=/home/daniel/a227-gortex
CG=$ISO/cgc
U=/home/daniel/.local/share/uv/tools/codegraphcontext
PYR=/home/daniel/.local/share/uv/python/cpython-3.14.5-linux-x86_64-gnu
PYM=/home/daniel/.local/share/uv/python/cpython-3.14-linux-x86_64-gnu
POOL=${A227_CGC_POOL_MB:-2048}
# Manager Y1.1: 재현 색인은 DB 경로만 db2 로 바꿈(그 밖 설정 동일). 기본 db.
DBD=${A227_CGC_DBDIR:-db}
case "$DBD" in db|db2|db3) ;; *) echo "dbdir must be db, db2 or db3 (Y1 · Y2)" >&2; exit 2;; esac
case "$POOL" in 2048|4096) POOLENV=(CGC_EMBEDDED_BUFFER_POOL_MB="$POOL");; default) POOLENV=();; *) echo "pool must be 2048, 4096 or default (X9 · Y2)" >&2; exit 2;; esac
exec /usr/bin/bwrap \
  --unshare-all --new-session --die-with-parent \
  --proc /proc --dev /dev --tmpfs /tmp --tmpfs /run \
  --ro-bind /usr /usr \
  --symlink usr/bin /bin --symlink usr/lib /lib --symlink usr/lib64 /lib64 --symlink usr/sbin /sbin \
  --ro-bind /etc/passwd /etc/passwd --ro-bind /etc/group /etc/group \
  --ro-bind /etc/nsswitch.conf /etc/nsswitch.conf --ro-bind /etc/ld.so.cache /etc/ld.so.cache \
  --ro-bind "$U" "$U" --ro-bind "$PYR" "$PYR" --symlink "$PYR" "$PYM" \
  --ro-bind "$CG/etc" "$CG/etc" \
  --bind "$CG/home" "$CG/home" --bind "$CG/$DBD" "$CG/$DBD" --bind "$CG/snap" "$CG/snap" \
  --bind "$CG/cwd" "$CG/cwd" --bind "$CG/log" "$CG/log" \
  --chdir "$CG/cwd" \
  --remount-ro / \
  /usr/bin/env -i \
    HOME="$CG/home" PATH="$U/bin:/usr/bin:/bin" LANG=C.UTF-8 \
    DEFAULT_DATABASE=kuzudb CGC_RUNTIME_DB_TYPE=kuzudb SCIP_INDEXER=false \
    CGC_RUNTIME_DB_PATH="$CG/$DBD/kuzudb" \
    ENABLE_AUTO_WATCH=false CGC_IGNORE_PROJECT_ENV=1 ${POOLENV[@]+"${POOLENV[@]}"} \
    GIT_CEILING_DIRECTORIES="$CG/snap" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null \
  /usr/bin/sh -c '/usr/bin/sh -c "ls /proc/\$PPID/fd > /tmp/.a227-fd; for i in 0 1 2; do readlink /proc/\$PPID/fd/\$i; done > /tmp/.a227-fdt"; f=$(tr "\n" " " < /tmp/.a227-fd); s=$(grep -c "^socket:" /tmp/.a227-fdt); [ "$f" = "0 1 2 " ] && [ "$s" = 0 ] || { echo "A227 FD CHECK FAIL: fds=[$f] stdio-sockets=$s" >&2; exit 97; }; exec "$@"' a227-fdcheck "$@"
