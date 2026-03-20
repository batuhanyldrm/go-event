
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
COUNT="${1:-50}"

echo "→ $BASE_URL to the address $COUNT event sending..."

for i in $(seq 1 "$COUNT"); do
  TS=$(date +%s)
  STATUS=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST "$BASE_URL/events" \
    -H "Content-Type: application/json" \
    -d "{
      \"event_name\":  \"product_view\",
      \"user_id\":     \"user_$((RANDOM % 50 + 1))\",
      \"timestamp\":   $TS,
      \"channel\":     \"web\",
      \"campaign_id\": \"cmp_$(( i % 5 + 1 ))\",
      \"tags\":        [\"electronics\", \"flash_sale\"],
      \"metadata\":    {\"product_id\": \"prod-$i\", \"price\": 99.99, \"currency\": \"TRY\"}
    }")
  echo "[$i/$COUNT] HTTP $STATUS"
done

echo "✓ Completed."
