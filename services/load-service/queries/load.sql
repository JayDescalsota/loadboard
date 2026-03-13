-- name: CreateLoad :one
INSERT INTO loads (
  id,
  origin_unit,
  origin_street,
  origin_barangay,
  origin_city,
  origin_province,
  origin_zip_code,
  origin_longitude,
  origin_latitude,

  destination_unit,
  destination_street,
  destination_barangay,
  destination_city,
  destination_province,
  destination_zip_code,
  destination_longitude,
  destination_latitude,
  
  weight,
  dimension,
  price,
  pickup_time,
  delivery_time
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 
  $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, 
  $21, $22
) RETURNING *;

-- name: GetLoad :one
SELECT * FROM loads WHERE id = $1;

-- name: GetLoads :many
SELECT * FROM loads;