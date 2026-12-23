-- name: CreateCategory :one
INSERT INTO categories(
 user_id, name, type

) VALUES (
             $1, $2,$3
         ) RETURNING *;

-- name: GetCategory :one
SELECT * FROM categories
WHERE id = $1 And user_id =$2 LIMIT 1;
-- name: ListCategories :many
SELECT * FROM categories
WHERE user_id = $1
ORDER BY id;

-- name: ListCategoriesByType :many
SELECT * FROM categories
WHERE  user_id =$1 AND type=$2
ORDER BY id;
-- name: UpdateCategoryName :one
UPDATE categories
SET name = $3
WHERE id = $1 AND user_id =$2
RETURNING *;
-- name: DeleteCategory :execrows
DELETE FROM categories
WHERE id = $1 AND user_id = $2;;




