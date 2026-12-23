-- name: CreateRecord :one
INSERT INTO records(
    user_id, category_id,amount_cents,type,occurred_on,note

) VALUES (
             $1, $2,$3,$4,$5,$6
         ) RETURNING *;
-- name: GetRecord :one
SELECT r.* ,c.name AS category_name
FROM records r
JOIN categories c ON c.id = r.category_id
WHERE r.id = $1 AND r.user_id = $2 LIMIT 1;
-- name: UpdateRecord :one
UPDATE records
SET category_id = $3,amount_cents=$4,type=$5,occurred_on=$6,note=$7
WHERE id = $1 AND user_id =$2
RETURNING *;
-- name: DeleteRecord :execrows
DELETE FROM records
WHERE id = $1 AND user_id = $2;
-- name: ListRecords :many
SELECT r.* ,c.name AS category_name
FROM records r
JOIN categories c ON c.id = r.category_id
WHERE r.user_id = $1
AND (sqlc.narg('start_date')::date IS NULL OR r.occurred_on >= sqlc.narg('start_date'))
AND (sqlc.narg('end_date')::date IS NULL OR r.occurred_on < sqlc.narg('end_date'))
AND (sqlc.narg('type')::varchar IS NULL OR r.type = sqlc.narg('type'))
AND (sqlc.narg('category_id')::bigint IS NULL OR r.category_id = sqlc.narg('category_id'))
ORDER BY r.occurred_on DESC, r.id DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');
-- name: CountRecords :one
SELECT COUNT(*)
FROM records r
WHERE r.user_id = $1
  AND (sqlc.narg('start_date')::date IS NULL OR r.occurred_on >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::date IS NULL OR r.occurred_on < sqlc.narg('end_date'))
  AND (sqlc.narg('type')::varchar IS NULL OR r.type = sqlc.narg('type'))
  AND (sqlc.narg('category_id')::bigint IS NULL OR r.category_id = sqlc.narg('category_id'));
-- name: GetMonthlySummary :one
SELECT COALESCE(SUM(CASE WHEN type = 'income' THEN amount_cents ELSE 0 END), 0)::bigint AS income_cents,
COALESCE(SUM(CASE WHEN type = 'expense' THEN amount_cents ELSE 0 END), 0)::bigint AS expense_cents
FROM records
WHERE user_id = $1 AND occurred_on >= $2 AND occurred_on < $3;