#!/usr/bin/env bash
# Uji B15 (Payment). Pakai:  export TOKEN=<token admin>;  bash smoke3.sh
B=${B:-localhost:8080/api/v1}
R=$RANDOM
H=(-H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json')
FAIL=0
CODE=0

t() {  # t "<status>" METHOD /path [json]
  local want=$1 meth=$2 url=$3 args=()
  [ -n "$4" ] && args=(-d "$4")
  CODE=$(curl -s -o /tmp/out.json -w '%{http_code}' -X "$meth" "$B$url" "${H[@]}" "${args[@]}")
  if [[ "$CODE" =~ ^($want)$ ]]; then echo "OK   $meth $url -> $CODE"
  else echo "FAIL $meth $url -> $CODE (harap $want)"; jq -c . /tmp/out.json; FAIL=1; fi
}
last_id() { jq -r '.data.id' /tmp/out.json; }
pay_f()   { jq -r ".data.$1" /tmp/out.json; }
sale_f()  { curl -s "$B/sales/$SALE" "${H[@]}" | jq -r ".data.$1"; }
order_f() { curl -s "$B/service-orders/$OID" "${H[@]}" | jq -r ".data.$1"; }
stock()   { curl -s "$B/spareparts/$SPID" "${H[@]}" | jq -r '.data.stock'; }
expect()  { if [ "$2" = "$3" ]; then echo "OK   $1 = $2"; else echo "FAIL $1 = $2 (harap $3)"; FAIL=1; fi; }

echo "== Data pendukung =="
t 201 POST /customers "{\"name\":\"Budi $R\",\"phone\":\"0812$R$R\",\"address\":\"Medan\"}"; CID=$(last_id)
t 201 POST /vehicles "{\"customer_id\":$CID,\"plate_number\":\"BK $R AB\",\"brand\":\"Honda\",\"type\":\"Beat\",\"year\":2020}"; VID=$(last_id)
t 201 POST /service-items "{\"code\":\"SRV-$R\",\"name\":\"Servis $R\",\"category\":\"Mesin\",\"price\":30000,\"estimated_minutes\":20}"; SID=$(last_id)
t 201 POST /spareparts "{\"code\":\"PAY-$R\",\"name\":\"Oli $R\",\"unit\":\"pcs\",\"purchase_price\":15000,\"selling_price\":20000,\"stock\":10,\"min_stock\":2}"; SPID=$(last_id)
t 201 POST /sales "{\"customer_id\":$CID,\"discount\":0,\"items\":[{\"sparepart_id\":$SPID,\"qty\":2}]}"; SALE=$(last_id)
expect "total sale (20000x2)" "$(sale_f total)" 40000
expect "payment_status awal" "$(sale_f payment_status)" unpaid
expect "paid_amount awal" "$(sale_f paid_amount)" 0

echo "== Validasi input =="
t 422 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":0}"
t 422 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"bitcoin\",\"amount\":1000}"
t 422 POST /payments "{\"type\":\"invoice\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":1000}"
t 422 POST /payments '{"type":"sale","method":"cash","amount":1000}'
t 404 POST /payments '{"type":"sale","ref_id":999999,"method":"cash","amount":1000}'
t 404 POST /payments '{"type":"service_order","ref_id":999999,"method":"cash","amount":1000}'
t 400 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":40000,\"cash_received\":30000}"
t 400 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"transfer\",\"amount\":1000,\"cash_received\":1000}"
t 409 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":40001}"
expect "paid_amount tidak berubah oleh request gagal" "$(sale_f paid_amount)" 0

echo "== Bayar sebagian lalu lunas =="
t 201 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":15000,\"cash_received\":20000,\"note\":\"DP\"}"; P1=$(last_id)
expect "kembalian" "$(pay_f change_amount)" 5000
expect "status payment" "$(pay_f status)" active
expect "payment_status sale" "$(sale_f payment_status)" partial
expect "paid_amount sale" "$(sale_f paid_amount)" 15000
t 409 POST /sales/$SALE/cancel
expect "sale tetap completed (cancel ditolak)" "$(sale_f status)" completed
t 409 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":25001}"
t 201 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"qris\",\"amount\":25000}"; P2=$(last_id)
expect "payment_status sale" "$(sale_f payment_status)" paid
expect "paid_amount sale" "$(sale_f paid_amount)" 40000
t 409 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"transfer\",\"amount\":1}"

echo "== Daftar dan detail =="
t 200 GET "/payments?type=sale&ref_id=$SALE"
expect "jumlah payment sale ini" "$(jq '.data | length' /tmp/out.json)" 2
t 200 GET "/payments?type=sale&ref_id=$SALE&status=active"
t 400 GET "/payments?type=xxx"
t 400 GET "/payments?status=xxx"
t 400 GET "/payments?ref_id=$SALE"
t 400 GET "/payments?ref_id=abc&type=sale"
t 400 GET "/payments?page=0"
t 200 GET /payments/$P1
t 404 GET /payments/999999
t 400 GET /payments/abc

echo "== Void =="
t 422 POST /payments/$P1/void '{}'
t 422 POST /payments/$P1/void '{"reason":""}'
t 400 POST /payments/$P1/void '{"reason":"   "}'
t 200 POST /payments/$P1/void '{"reason":"salah input nominal"}'
expect "status P1" "$(pay_f status)" voided
expect "payment_status setelah void P1" "$(sale_f payment_status)" partial
expect "paid_amount setelah void P1" "$(sale_f paid_amount)" 25000
t 409 POST /payments/$P1/void '{"reason":"lagi"}'
t 404 POST /payments/999999/void '{"reason":"x"}'
t 409 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":15001}"
t 201 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"transfer\",\"amount\":15000}"; P3=$(last_id)
expect "payment_status sale" "$(sale_f payment_status)" paid

echo "== Void semua lalu batalkan sale =="
t 200 POST /payments/$P2/void '{"reason":"batal"}'
t 200 POST /payments/$P3/void '{"reason":"batal"}'
expect "payment_status setelah semua void" "$(sale_f payment_status)" unpaid
expect "paid_amount setelah semua void" "$(sale_f paid_amount)" 0
t 200 POST /sales/$SALE/cancel
expect "stok kembali setelah cancel" "$(stock)" 10
t 409 POST /payments "{\"type\":\"sale\",\"ref_id\":$SALE,\"method\":\"cash\",\"amount\":1000}"

echo "== Service order =="
ITEMS="[{\"type\":\"service\",\"item_id\":$SID,\"qty\":1},{\"type\":\"sparepart\",\"item_id\":$SPID,\"qty\":1}]"
ORD="{\"customer_id\":$CID,\"vehicle_id\":$VID,\"complaint\":\"Bayar tes\",\"discount\":0,\"items\":$ITEMS}"
t 201 POST /service-orders "$ORD"; OID=$(last_id)
expect "total order (30000+20000)" "$(order_f total)" 50000
expect "payment_status order awal" "$(order_f payment_status)" unpaid
t 409 POST /payments "{\"type\":\"service_order\",\"ref_id\":$OID,\"method\":\"cash\",\"amount\":1000}"
t 200 PATCH /service-orders/$OID/status '{"status":"in_progress"}'
t 409 POST /payments "{\"type\":\"service_order\",\"ref_id\":$OID,\"method\":\"cash\",\"amount\":1000}"
t 200 PATCH /service-orders/$OID/status '{"status":"completed"}'
t 201 POST /payments "{\"type\":\"service_order\",\"ref_id\":$OID,\"method\":\"cash\",\"amount\":20000,\"cash_received\":20000}"
expect "payment_status order" "$(order_f payment_status)" partial
expect "paid_amount order" "$(order_f paid_amount)" 20000
t 409 POST /payments "{\"type\":\"service_order\",\"ref_id\":$OID,\"method\":\"debit\",\"amount\":30001}"
t 201 POST /payments "{\"type\":\"service_order\",\"ref_id\":$OID,\"method\":\"debit\",\"amount\":30000}"; PO2=$(last_id)
expect "payment_status order" "$(order_f payment_status)" paid
t 200 POST /payments/$PO2/void '{"reason":"kartu ditolak"}'
expect "payment_status order setelah void" "$(order_f payment_status)" partial
expect "paid_amount order setelah void" "$(order_f paid_amount)" 20000
t 200 GET "/payments?type=service_order&ref_id=$OID"
expect "jumlah payment order ini" "$(jq '.data | length' /tmp/out.json)" 2

echo "== Order dibatalkan tidak bisa dibayar =="
t 201 POST /service-orders "$ORD"; OID2=$(last_id)
t 200 PATCH /service-orders/$OID2/status '{"status":"cancelled"}'
t 409 POST /payments "{\"type\":\"service_order\",\"ref_id\":$OID2,\"method\":\"cash\",\"amount\":1000}"

echo
echo "Catatan: uji role kasir/mekanik belum bisa karena belum ada API user."
[ $FAIL = 0 ] && echo "SEMUA LULUS" || echo "ADA YANG GAGAL"
