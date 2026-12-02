#!/usr/bin/env bash
# Uji User Management + matriks role. Jalankan dengan TOKEN berisi token admin:
#   export TOKEN=$(curl ... )   lalu   bash smoke5.sh
B=${B:-localhost:8080/api/v1}
R=$RANDOM
FAIL=0
CODE=0
PASS1="Rahasia123"

# tk TOKEN STATUS METHOD /path [json]
tk() {
  local tok=$1 want=$2 meth=$3 url=$4 args=()
  [ -n "$5" ] && args=(-d "$5")
  CODE=$(curl -s -o /tmp/out.json -w '%{http_code}' -X "$meth" "$B$url" \
    -H "Authorization: Bearer $tok" -H 'Content-Type: application/json' "${args[@]}")
  if [[ "$CODE" =~ ^($want)$ ]]; then echo "OK   $meth $url -> $CODE"
  else echo "FAIL $meth $url -> $CODE (harap $want)"; jq -c . /tmp/out.json; FAIL=1; fi
}
t()        { tk "$TOKEN" "$@"; }
last_id()  { jq -r '.data.id' /tmp/out.json; }
expect()   { if [ "$2" = "$3" ]; then echo "OK   $1 = $2"; else echo "FAIL $1 = $2 (harap $3)"; FAIL=1; fi; }
login()    { curl -s -X POST "$B/auth/login" -H 'Content-Type: application/json' \
               -d "{\"username\":\"$1\",\"password\":\"$2\"}" | jq -r '.data.token'; }
login_code() { curl -s -o /dev/null -w '%{http_code}' -X POST "$B/auth/login" \
               -H 'Content-Type: application/json' -d "{\"username\":\"$1\",\"password\":\"$2\"}"; }

echo "== Tanpa token =="
CODE=$(curl -s -o /dev/null -w '%{http_code}' "$B/users"); expect "users tanpa token" "$CODE" 401

echo "== Buat user =="
t 201 POST /users "{\"name\":\"Kasir $R\",\"username\":\"kasir$R\",\"email\":\"kasir$R@andymotor.local\",\"password\":\"$PASS1\",\"role\":\"kasir\"}"; KID=$(last_id)
expect "role" "$(jq -r '.data.role' /tmp/out.json)" kasir
expect "status awal" "$(jq -r '.data.status' /tmp/out.json)" aktif
expect "password tidak bocor" "$(jq -r '.data | tostring | test("password"; "i")' /tmp/out.json)" false
t 201 POST /users "{\"name\":\"Mekanik $R\",\"username\":\"mekanik$R\",\"email\":\"mekanik$R@andymotor.local\",\"password\":\"$PASS1\",\"role\":\"mekanik\"}"; MID=$(last_id)
t 409 POST /users "{\"name\":\"X\",\"username\":\"kasir$R\",\"email\":\"lain$R@andymotor.local\",\"password\":\"$PASS1\",\"role\":\"kasir\"}"
t 409 POST /users "{\"name\":\"X\",\"username\":\"lain$R\",\"email\":\"kasir$R@andymotor.local\",\"password\":\"$PASS1\",\"role\":\"kasir\"}"
t 422 POST /users "{\"name\":\"\",\"username\":\"u$R\",\"email\":\"u$R@x.id\",\"password\":\"$PASS1\",\"role\":\"kasir\"}"
t 422 POST /users "{\"name\":\"X\",\"username\":\"u$R\",\"email\":\"u$R@x.id\",\"password\":\"pendek\",\"role\":\"kasir\"}"
t 422 POST /users "{\"name\":\"X\",\"username\":\"u$R\",\"email\":\"u$R@x.id\",\"password\":\"$PASS1\",\"role\":\"bos\"}"
t 422 POST /users "{\"name\":\"X\",\"username\":\"u$R\",\"email\":\"bukan-email\",\"password\":\"$PASS1\",\"role\":\"kasir\"}"
t 422 POST /users "{\"name\":\"X\",\"username\":\"a b\",\"email\":\"u$R@x.id\",\"password\":\"$PASS1\",\"role\":\"kasir\"}"

echo "== Daftar dan detail =="
t 200 GET "/users?role=kasir"
expect "kasir baru ada di daftar" "$(jq "[.data[] | select(.id==$KID)] | length" /tmp/out.json)" 1
t 200 GET "/users?q=mekanik$R"
expect "pencarian mekanik" "$(jq '.data | length' /tmp/out.json)" 1
t 400 GET "/users?role=xxx"
t 400 GET "/users?status=xxx"
t 200 GET /users/$KID
t 404 GET /users/999999
t 400 GET /users/abc

echo "== Ubah user =="
t 200 PUT /users/$KID "{\"name\":\"Kasir Baru $R\",\"email\":\"kasir$R@andymotor.local\",\"role\":\"kasir\",\"status\":\"aktif\"}"
expect "nama berubah" "$(jq -r '.data.name' /tmp/out.json)" "Kasir Baru $R"
t 422 PUT /users/$KID "{\"name\":\"X\",\"email\":\"kasir$R@andymotor.local\",\"role\":\"bos\",\"status\":\"aktif\"}"
t 404 PUT /users/999999 "{\"name\":\"X\",\"email\":\"x$R@andymotor.local\",\"role\":\"kasir\",\"status\":\"aktif\"}"

echo "== Aturan akun sendiri =="
SELF=$(curl -s "$B/auth/me" -H "Authorization: Bearer $TOKEN")
SID=$(jq -r '.data.id' <<<"$SELF")
t 409 PUT /users/$SID "$(jq -c '.data | {name,email,role:"kasir",status}' <<<"$SELF")"
t 409 PATCH /users/$SID/status '{"status":"nonaktif"}'
t 200 PUT /users/$SID "$(jq -c '.data | {name,email,role,status}' <<<"$SELF")"

echo "== Data pendukung untuk uji role =="
t 201 POST /spareparts "{\"code\":\"USR-$R\",\"name\":\"Kampas $R\",\"unit\":\"pcs\",\"purchase_price\":15000,\"selling_price\":20000,\"stock\":10,\"min_stock\":2}"; SPID=$(last_id)
t 201 POST /sales "{\"discount\":0,\"items\":[{\"sparepart_id\":$SPID,\"qty\":1}]}"; SALE=$(last_id)
t 201 POST /customers "{\"name\":\"Budi $R\",\"phone\":\"0813$R$R\",\"address\":\"Pontianak\"}"; CID=$(last_id)
t 201 POST /vehicles "{\"customer_id\":$CID,\"plate_number\":\"KB $R AB\",\"brand\":\"Honda\",\"type\":\"Beat\",\"year\":2020}"; VID=$(last_id)
t 201 POST /service-items "{\"code\":\"SRU-$R\",\"name\":\"Servis $R\",\"category\":\"Mesin\",\"price\":30000,\"estimated_minutes\":20}"; SID2=$(last_id)
t 201 POST /service-orders "{\"customer_id\":$CID,\"vehicle_id\":$VID,\"complaint\":\"Uji role\",\"discount\":0,\"items\":[{\"type\":\"service\",\"item_id\":$SID2,\"qty\":1}]}"; OID=$(last_id)

echo "== Matriks role: kasir =="
KT=$(login "kasir$R" "$PASS1")
expect "token kasir terisi" "$([ -n "$KT" ] && [ "$KT" != null ] && echo ya || echo tidak)" ya
tk "$KT" 403 GET /users
tk "$KT" 403 GET /reports/sales
tk "$KT" 403 GET /stock-movements
tk "$KT" 200 GET /dashboard/summary
tk "$KT" 200 GET /customers
tk "$KT" 403 POST /sales/$SALE/cancel
tk "$KT" 201 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":5000,\"cash_received\":5000}"; PID=$(last_id)
tk "$KT" 403 POST /payments/$PID/void '{"reason":"coba"}'
t 200 POST /payments/$PID/void '{"reason":"uji role"}'

echo "== Matriks role: mekanik =="
MT=$(login "mekanik$R" "$PASS1")
expect "token mekanik terisi" "$([ -n "$MT" ] && [ "$MT" != null ] && echo ya || echo tidak)" ya
tk "$MT" 403 GET /users
tk "$MT" 403 GET /dashboard/summary
tk "$MT" 403 GET /reports/sales
tk "$MT" 403 GET /payments
tk "$MT" 403 POST /service-orders '{}'
tk "$MT" 200 GET /service-orders
tk "$MT" 200 PATCH /service-orders/$OID/status '{"status":"in_progress"}'

echo "== Nonaktifkan dan aktifkan user =="
t 200 PATCH /users/$KID/status '{"status":"nonaktif"}'
tk "$KT" 401 GET /customers
expect "login user nonaktif" "$(login_code "kasir$R" "$PASS1")" 403
t 422 PATCH /users/$KID/status '{"status":"hilang"}'
t 200 PATCH /users/$KID/status '{"status":"aktif"}'
expect "login setelah diaktifkan" "$(login_code "kasir$R" "$PASS1")" 200

echo "== Reset password oleh admin =="
t 422 PATCH /users/$KID/password '{"password":"pendek"}'
t 404 PATCH /users/999999/password '{"password":"Baru12345"}'
t 200 PATCH /users/$KID/password '{"password":"Baru12345"}'
expect "login dengan password lama" "$(login_code "kasir$R" "$PASS1")" 401
expect "login dengan password baru" "$(login_code "kasir$R" "Baru12345")" 200

echo "== Ganti password sendiri =="
KT=$(login "kasir$R" "Baru12345")
tk "$KT" 422 POST /auth/change-password '{"old_password":"salah","new_password":"Terbaru123"}'
tk "$KT" 422 POST /auth/change-password '{"old_password":"Baru12345","new_password":"Baru12345"}'
tk "$KT" 422 POST /auth/change-password '{"old_password":"Baru12345","new_password":"pendek"}'
tk "" 401 POST /auth/change-password '{"old_password":"a","new_password":"b"}'
tk "$KT" 200 POST /auth/change-password '{"old_password":"Baru12345","new_password":"Terbaru123"}'
expect "login password lama" "$(login_code "kasir$R" "Baru12345")" 401
expect "login password baru" "$(login_code "kasir$R" "Terbaru123")" 200

echo
[ $FAIL = 0 ] && echo "SEMUA LULUS" || echo "ADA YANG GAGAL"