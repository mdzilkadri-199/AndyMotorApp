#!/usr/bin/env bash
# Uji B16 (Stok & Stock Movement). Pakai:  export TOKEN=...;  bash smoke6.sh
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
field()   { jq -r ".data.$1" /tmp/out.json; }
stock()   { curl -s "$B/spareparts/$1" "${H[@]}" | jq -r '.data.stock'; }
expect()  { if [ "$2" = "$3" ]; then echo "OK   $1 = $2"; else echo "FAIL $1 = $2 (harap $3)"; FAIL=1; fi; }
sale_body() { echo "{\"discount\":0,\"items\":[{\"sparepart_id\":$1,\"qty\":$2}]}"; }

echo "== Tanpa token =="
CODE=$(curl -s -o /dev/null -w '%{http_code}' "$B/stock-movements"); expect "stock tanpa token" "$CODE" 401

echo "== Data pendukung =="
t 201 POST /spareparts "{\"code\":\"STK-$R\",\"name\":\"Filter $R\",\"unit\":\"pcs\",\"purchase_price\":10000,\"selling_price\":15000,\"stock\":10,\"min_stock\":2}"; SPID=$(last_id)
expect "stok awal" "$(stock $SPID)" 10

echo "== Stok masuk =="
t 201 POST /stock-movements/in "{\"sparepart_id\":$SPID,\"qty\":5,\"note\":\"dari supplier\"}"
expect "type" "$(field type)" in
expect "stock_before" "$(field stock_before)" 10
expect "stock_after" "$(field stock_after)" 15
expect "stok sparepart" "$(stock $SPID)" 15
t "400|422" POST /stock-movements/in "{\"sparepart_id\":$SPID,\"qty\":0}"
t "400|422" POST /stock-movements/in "{\"sparepart_id\":$SPID,\"qty\":-3}"
t 404 POST /stock-movements/in '{"sparepart_id":999999,"qty":1}'
t "400|422" POST /stock-movements/in '{"bukan json'
expect "stok tidak berubah oleh request gagal" "$(stock $SPID)" 15

echo "== Koreksi stok =="
t 201 POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"new_stock\":12,\"note\":\"opname\"}"
expect "type" "$(field type)" adjustment
expect "stock_before" "$(field stock_before)" 15
expect "stock_after" "$(field stock_after)" 12
expect "stok sparepart" "$(stock $SPID)" 12
t "400|422" POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"new_stock\":12,\"note\":\"sama\"}"
t "400|422" POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"new_stock\":-1,\"note\":\"negatif\"}"
t "400|422" POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"new_stock\":5,\"note\":\"   \"}"
t "400|422" POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"note\":\"tanpa new_stock\"}"
t 404 POST /stock-movements/adjust '{"sparepart_id":999999,"new_stock":1,"note":"x"}'
t 201 POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"new_stock\":0,\"note\":\"barang rusak\"}"
expect "stok boleh 0" "$(stock $SPID)" 0
t 201 POST /stock-movements/adjust "{\"sparepart_id\":$SPID,\"new_stock\":10,\"note\":\"stok ulang\"}"

echo "== Penjualan mengurangi stok =="
t 201 POST /sales "$(sale_body $SPID 4)"; SALE=$(last_id)
expect "stok setelah jual 4" "$(stock $SPID)" 6
t "400|409|422" POST /sales "$(sale_body $SPID 7)"
expect "stok tidak berubah saat jual melebihi stok" "$(stock $SPID)" 6
t 200 POST /sales/$SALE/cancel
expect "stok kembali setelah cancel" "$(stock $SPID)" 10

echo "== Riwayat movement =="
t 200 GET "/stock-movements?sparepart_id=$SPID"
expect "ada >= 5 movement" "$([ "$(jq '.data | length' /tmp/out.json)" -ge 5 ] && echo ya || echo tidak)" ya
t 200 GET "/stock-movements?sparepart_id=$SPID&type=out"
expect "movement out >= 1" "$([ "$(jq '.data | length' /tmp/out.json)" -ge 1 ] && echo ya || echo tidak)" ya
t 200 GET "/stock-movements?sparepart_id=$SPID&type=OUT"
t 200 GET "/stock-movements?sparepart_id=$SPID&limit=2&page=1"
expect "limit 2 dihormati" "$(jq '.data | length' /tmp/out.json)" 2
t 400 GET "/stock-movements?type=keluar"

echo "== Konkurensi: 10 penjualan paralel, stok 5 =="
t 201 POST /spareparts "{\"code\":\"CON-$R\",\"name\":\"Busi $R\",\"unit\":\"pcs\",\"purchase_price\":5000,\"selling_price\":8000,\"stock\":5,\"min_stock\":1}"; CSP=$(last_id)
rm -f /tmp/conc.out
for i in $(seq 1 10); do
  curl -s -o /dev/null -w '%{http_code}\n' -X POST "$B/sales" "${H[@]}" -d "$(sale_body $CSP 1)" >> /tmp/conc.out &
done
wait
expect "penjualan berhasil (201)" "$(grep -c '^201$' /tmp/conc.out)" 5
expect "stok akhir tidak negatif" "$(stock $CSP)" 0

echo "== Info: service order dengan sparepart =="
t 201 POST /customers "{\"name\":\"Stok $R\",\"phone\":\"0814$R$R\",\"address\":\"Pontianak\"}"; CID=$(last_id)
t 201 POST /vehicles "{\"customer_id\":$CID,\"plate_number\":\"KB $R ST\",\"brand\":\"Yamaha\",\"type\":\"Mio\",\"year\":2019}"; VID=$(last_id)
t 201 POST /service-orders "{\"customer_id\":$CID,\"vehicle_id\":$VID,\"complaint\":\"Uji stok\",\"discount\":0,\"items\":[{\"type\":\"sparepart\",\"item_id\":$SPID,\"qty\":2}]}"; OID=$(last_id)
echo "INFO stok setelah order dibuat   : $(stock $SPID) (sebelum: 10)"
t 200 PATCH /service-orders/$OID/status '{"status":"in_progress"}'
echo "INFO stok setelah in_progress    : $(stock $SPID)"
t 200 PATCH /service-orders/$OID/status '{"status":"completed"}'
echo "INFO stok setelah completed      : $(stock $SPID)"
echo "INFO kalau stok tetap 10, sparepart di service order belum mengurangi stok"

echo
[ $FAIL = 0 ] && echo "SEMUA LULUS" || echo "ADA YANG GAGAL"