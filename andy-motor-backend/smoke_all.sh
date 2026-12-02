#!/usr/bin/env bash
# Jalankan semua smoke test berurutan.
#   read -s ADMIN_PASSWORD; export ADMIN_PASSWORD
#   bash smoke_all.sh
B=${B:-localhost:8080/api/v1}
ADMIN_USER=${ADMIN_USER:-admin}
if [ -z "$ADMIN_PASSWORD" ]; then echo "Isi ADMIN_PASSWORD dulu"; exit 2; fi

TOKEN=$(curl -s -X POST "$B/auth/login" -H 'Content-Type: application/json' \
  -d "$(jq -n --arg u "$ADMIN_USER" --arg p "$ADMIN_PASSWORD" '{username:$u,password:$p}')" \
  | jq -r '.data.token')
if [ -z "$TOKEN" ] || [ "$TOKEN" = null ]; then echo "Login admin gagal"; exit 2; fi
export TOKEN B

SUMMARY=(); FAILED=0
for s in smoke3 smoke4 smoke5 smoke6; do
  if [ ! -f "$s.sh" ]; then SUMMARY+=("SKIP  $s (file tidak ada)"); continue; fi
  bash "$s.sh" > "/tmp/$s.out" 2>&1
  oks=$(grep -c '^OK ' "/tmp/$s.out"); fails=$(grep -c '^FAIL' "/tmp/$s.out")
  if [ "$fails" = 0 ] && grep -q 'SEMUA LULUS' "/tmp/$s.out"; then
    SUMMARY+=("LULUS $s  ($oks cek)")
  else
    SUMMARY+=("GAGAL $s  ($fails gagal, lihat /tmp/$s.out)"); FAILED=1
  fi
done

echo; echo "== Ringkasan =="
printf '%s\n' "${SUMMARY[@]}"
if [ $FAILED = 0 ]; then echo "SEMUA SMOKE TEST LULUS"; else echo "ADA YANG GAGAL"; exit 1; fi
