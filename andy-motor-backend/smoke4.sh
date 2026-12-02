#!/usr/bin/env bash
# Uji B17 (Reports & Dashboard). Pakai:  export TOKEN=<token admin>;  bash smoke4.sh
B=${B:-localhost:8080/api/v1}
R=$RANDOM
H=(-H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json')
FAIL=0
CODE=0

t() {
  local want=$1 meth=$2 url=$3 args=()
  [ -n "$4" ] && args=(-d "$4")
  CODE=$(curl -s -o /tmp/out.json -w '%{http_code}' -X "$meth" "$B$url" "${H[@]}" "${args[@]}")
  if [[ "$CODE" =~ ^($want)$ ]]; then echo "OK   $meth $url -> $CODE"
  else echo "FAIL $meth $url -> $CODE (harap $want)"; jq -c . /tmp/out.json; FAIL=1; fi
}
last_id() { jq -r '.data.id' /tmp/out.json; }
get()     { curl -s "$B$1" "${H[@]}" | jq -r "$2"; }
expect()  { if [ "$2" = "$3" ]; then echo "OK   $1 = $2"; else echo "FAIL $1 = $2 (harap $3)"; FAIL=1; fi; }

TODAY=$(date +%F)

echo "== Tanpa token =="
CODE=$(curl -s -o /dev/null -w '%{http_code}' "$B/dashboard/summary"); expect "dashboard tanpa token" "$CODE" 401
CODE=$(curl -s -o /dev/null -w '%{http_code}' "$B/reports/sales"); expect "report tanpa token" "$CODE" 401

echo "== Baseline =="
t 200 GET /dashboard/summary
REV0=$(get /dashboard/summary '.data.today.revenue')
SALES0=$(get /dashboard/summary '.data.today.sales_count')
REC0=$(get /dashboard/summary '.data.receivables.sale_outstanding')
LOW0=$(get /dashboard/summary '.data.low_stock_count')

echo "== Data pendukung =="
t 201 POST /spareparts "{\"code\":\"RPT-$R\",\"name\":\"Rem $R\",\"unit\":\"pcs\",\"purchase_price\":15000,\"selling_price\":20000,\"stock\":1,\"min_stock\":2}"; SPID=$(last_id)
t 201 POST /sales "{\"discount\":0,\"items\":[{\"sparepart_id\":$SPID,\"qty\":1}]}"; SALE=$(last_id)
expect "outstanding naik" "$(get /dashboard/summary '.data.receivables.sale_outstanding')" $((REC0 + 20000))
expect "sales_count naik" "$(get /dashboard/summary '.data.today.sales_count')" $((SALES0 + 1))
expect "revenue belum berubah" "$(get /dashboard/summary '.data.today.revenue')" $REV0

t 201 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":20000,\"cash_received\":20000}"; PID=$(last_id)
expect "revenue naik" "$(get /dashboard/summary '.data.today.revenue')" $((REV0 + 20000))
expect "outstanding kembali" "$(get /dashboard/summary '.data.receivables.sale_outstanding')" $REC0
expect "low stock bertambah (stok 0 <= min 2)" "$(get /dashboard/summary '.data.low_stock_count')" $((LOW0 + 1))

t 200 POST /payments/$PID/void '{"reason":"uji laporan"}'
expect "revenue turun setelah void" "$(get /dashboard/summary '.data.today.revenue')" $REV0

echo "== Laporan penjualan =="
t 200 GET "/reports/sales?from=$TODAY&to=$TODAY"
expect "periode from" "$(jq -r '.data.period.from' /tmp/out.json)" "$TODAY"
t 200 GET /reports/sales
t 400 GET "/reports/sales?from=2026-13-01"
t 400 GET "/reports/sales?from=2026-10-10&to=2026-10-01"
t 400 GET "/reports/sales?from=2020-01-01&to=2026-10-10"

echo "== Laporan service order =="
t 200 GET "/reports/service-orders?from=$TODAY&to=$TODAY"
t 400 GET "/reports/service-orders?to=abc"

echo "== Laporan pembayaran =="
t 200 GET "/reports/payments?from=$TODAY&to=$TODAY"
expect "voided_count >= 1" "$([ "$(jq -r '.data.voided_count' /tmp/out.json)" -ge 1 ] && echo ya || echo tidak)" ya
t 200 GET "/reports/payments?from=$TODAY&to=$TODAY&method=cash"
t 400 GET "/reports/payments?method=bitcoin"

echo "== Laporan stok =="
t 200 GET /reports/stock
t 200 GET "/reports/stock?low_only=true"
expect "item low stok ada" "$(jq -r "[.data.items[] | select(.id==$SPID)] | length" /tmp/out.json)" 1
expect "is_low true" "$(jq -r "[.data.items[] | select(.id==$SPID)][0].is_low" /tmp/out.json)" true
t 400 GET "/reports/stock?low_only=maybe"

echo
echo "Catatan: uji role kasir/mekanik (kasir 403 di /reports, mekanik 403 di /dashboard) menunggu API user."
[ $FAIL = 0 ] && echo "SEMUA LULUS" || echo "ADA YANG GAGAL"