CREATE TABLE "users" (
                         "id" bigserial PRIMARY KEY,
                         "username" varchar UNIQUE NOT NULL,
                         "password_hash" varchar NOT NULL,
                         "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE TABLE "categories" (
                              "id" bigserial PRIMARY KEY,
                              "user_id" bigint NOT NULL,
                              "name" varchar NOT NULL,
                              "type" varchar NOT NULL
);

CREATE TABLE "records" (
                           "id" bigserial PRIMARY KEY,
                           "user_id" bigint NOT NULL,
                           "category_id" bigint NOT NULL,
                           "amount_cents" bigint NOT NULL,
                           "type" varchar NOT NULL,
                           "occurred_on" date NOT NULL,
                           "note" varchar NOT NULL DEFAULT '',
                           "created_at" timestamptz NOT NULL DEFAULT (now())
);

CREATE UNIQUE INDEX ON "categories" ("user_id", "type", "name");

CREATE INDEX ON "records" ("user_id", "occurred_on");

CREATE INDEX ON "records" ("category_id");

ALTER TABLE "categories" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "records" ADD FOREIGN KEY ("user_id") REFERENCES "users" ("id") DEFERRABLE INITIALLY IMMEDIATE;

ALTER TABLE "records" ADD FOREIGN KEY ("category_id") REFERENCES "categories" ("id") DEFERRABLE INITIALLY IMMEDIATE;
