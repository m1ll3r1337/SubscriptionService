-- name: CreateSubscription :one
INSERT INTO subscriptions(id,
                          service_name,
                          price,
                          user_id,
                          start_date,
                          end_date)
VALUES (@id,
        @service_name,
        @price,
        @user_id,
        @start_date,
        @end_date) RETURNING id,
          service_name,
          price,
          user_id,
          start_date,
          end_date;

-- name: GetSubscription :one
SELECT *
FROM subscriptions
WHERE id = $1 LIMIT 1;

-- name: UpdateSubscription :one
UPDATE subscriptions
SET
    price        = @price,
    start_date   = @start_date,
    end_date     = @end_date
WHERE id = @id RETURNING *;

-- name: DeleteSubscription :exec
DELETE
FROM subscriptions
WHERE id = $1;

-- name: ListSubscriptions :many
SELECT id,
       service_name,
       price,
       user_id,
       start_date,
       end_date,
       COUNT(*) OVER() AS total_count
FROM subscriptions
WHERE (user_id = $1 OR $1 = '00000000-0000-0000-0000-000000000000')
  AND (service_name = $2 OR $2 = '')
ORDER BY start_date DESC
OFFSET $3 LIMIT $4;

-- name: CalculateTotalCostForPeriod :one
SELECT COALESCE(SUM(
                        (
                            LEAST(
                                    EXTRACT(YEAR FROM COALESCE(s.end_date, p.end_period)) * 12
                                        + EXTRACT(MONTH FROM COALESCE(s.end_date, p.end_period)),
                                    EXTRACT(YEAR FROM p.end_period) * 12 + EXTRACT(MONTH FROM p.end_period)
                            )
                                -
                            GREATEST(
                                    EXTRACT(YEAR FROM s.start_date) * 12 + EXTRACT(MONTH FROM s.start_date),
                                    EXTRACT(YEAR FROM p.start_period) * 12 + EXTRACT(MONTH FROM p.start_period)
                            )
                                + 1
                            ) * s.price
                ), 0)::int AS total_cost
FROM subscriptions s
         CROSS JOIN (
    SELECT
        @start_period::date AS start_period,
            @end_period::date AS end_period
) p
WHERE
    (@user_id::uuid = '00000000-0000-0000-0000-000000000000' OR s.user_id = @user_id::uuid)
  AND (@service_name::text = '' OR s.service_name = @service_name::text)
  AND s.start_date <= p.end_period
  AND (s.end_date IS NULL OR s.end_date >= p.start_period);