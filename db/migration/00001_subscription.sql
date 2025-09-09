-- +goose Up
-- +goose StatementBegin
CREATE TABLE "subscriptions"
(
    "id" UUID PRIMARY KEY,
    "service_name" text NOT NULL,
    "price" integer NOT NULL CHECK (price > 0),
    "user_id" UUID NOT NULL,
    "start_date" DATE NOT NULL CHECK (EXTRACT(DAY FROM start_date) = 1),
    "end_date" DATE CHECK (
        (EXTRACT(DAY FROM end_date) = 1 AND
         (end_date >= start_date)
            )
        )
);

CREATE INDEX idx_user_id ON subscriptions(user_id);
CREATE INDEX idx_service_name ON subscriptions(service_name);
CREATE INDEX idx_start_date ON subscriptions(start_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE subscriptions;
-- +goose StatementEnd
