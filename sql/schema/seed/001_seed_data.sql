-- Development seed data.
--
-- Run it after the migrations, and re-run it as often as you like:
--
--   goose -dir sql/schema/seed -no-versioning postgres "$DB_URL" up
--
-- -no-versioning keeps these statements out of goose_db_version, so they never
-- collide with the numbered migrations in sql/schema and the file can be
-- re-applied at any time. Every row uses a fixed id and ON CONFLICT DO NOTHING,
-- so running it twice is a no-op rather than a duplicate key error.
--
-- Demo accounts (throwaway credentials, safe to commit):
--   admin@cinehold.test / password123   is_admin = true
--   user@cinehold.test  / password123   is_admin = false
--

-- +goose Up

-- Users ---------------------------------------------------------------------
INSERT INTO users (id, email, is_admin, hashed_password)
VALUES
    (
        '00000000-0000-4000-8000-000000000001',
        'admin@cinehold.test',
        true,
        '$argon2id$v=19$m=65536,t=3,p=4$3o8YhEDF7j3AW8FQ/z5wJw$Om6ZOQ8u3bQcTE5mZ8kNNSYy3roNFpEcoOiEYTwZeKk'
    ),
    (
        '00000000-0000-4000-8000-000000000002',
        'user@cinehold.test',
        false,
        '$argon2id$v=19$m=65536,t=3,p=4$3o8YhEDF7j3AW8FQ/z5wJw$Om6ZOQ8u3bQcTE5mZ8kNNSYy3roNFpEcoOiEYTwZeKk'
    ) ON CONFLICT (id) DO NOTHING;

-- Locations -------------------------------------------------------------------
INSERT INTO locations (id, name, address, google_map_url)
VALUES
    (
        '10000000-0000-4000-8000-000000000001',
        'Cinehold Grand Mall',
        '12 Reactor Road, Kampala',
        'https://maps.google.com/?q=12+Reactor+Road+Kampala'
    ),
    (
        '10000000-0000-4000-8000-000000000002',
        'Cinehold Downtown',
        '45 Market Street, Kampala',
        'https://maps.google.com/?q=45+Market+Street+Kampala'
    ) ON CONFLICT (id) DO NOTHING;

-- Cinemas --------------------------------------------------------------------
INSERT INTO cinemas (id, location_id, name, experience_types, seat_map)
VALUES
    (
        '20000000-0000-4000-8000-000000000001',
        '10000000-0000-4000-8000-000000000001',
        'Screen 1',
        '["2D", "3D"]',
        '{
            "rows": [
                {"row": "A", "seats": [
                    {"number": 1, "type": "regular"}, {"number": 2, "type": "regular"},
                    {"number": 3, "type": "regular"}, {"number": 4, "type": "regular"},
                    {"number": 5, "type": "regular"}, {"number": 6, "type": "regular"},
                    {"number": 7, "type": "regular"}, {"number": 8, "type": "regular"}
                ]},
                {"row": "B", "seats": [
                    {"number": 1, "type": "regular"}, {"number": 2, "type": "regular"},
                    {"number": 3, "type": "regular"}, {"number": 4, "type": "regular"},
                    {"number": 5, "type": "regular"}, {"number": 6, "type": "regular"},
                    {"number": 7, "type": "regular"}, {"number": 8, "type": "regular"}
                ]},
                {"row": "C", "seats": [
                    {"number": 1, "type": "regular"}, {"number": 2, "type": "regular"},
                    {"number": 3, "type": "regular"}, {"number": 4, "type": "regular"},
                    {"number": 5, "type": "regular"}, {"number": 6, "type": "regular"},
                    {"number": 7, "type": "regular"}, {"number": 8, "type": "regular"}
                ]}
            ],
            "total_seats": 24,
            "screen": "center"
        }'::jsonb
    ),
    (
        '20000000-0000-4000-8000-000000000002',
        '10000000-0000-4000-8000-000000000001',
        'VIP Screen',
        '["2D", "IMAX"]',
        '{
            "rows": [
                {"row": "A", "seats": [
                    {"number": 1, "type": "vip"}, {"number": 2, "type": "vip"},
                    {"number": 3, "type": "vip"}, {"number": 4, "type": "vip"}
                ]},
                {"row": "B", "seats": [
                    {"number": 1, "type": "vip"}, {"number": 2, "type": "vip"},
                    {"number": 3, "type": "vip"}, {"number": 4, "type": "vip"}
                ]}
            ],
            "total_seats": 8,
            "screen": "center"
        }'::jsonb
    ),
    (
        '20000000-0000-4000-8000-000000000003',
        '10000000-0000-4000-8000-000000000002',
        'Downtown Screen 1',
        '["2D"]',
        '{
            "rows": [
                {"row": "A", "seats": [
                    {"number": 1, "type": "regular"}, {"number": 2, "type": "regular"},
                    {"number": 3, "type": "regular"}, {"number": 4, "type": "regular"}
                ]},
                {"row": "B", "seats": [
                    {"number": 1, "type": "regular"}, {"number": 2, "type": "regular"},
                    {"number": 3, "type": "regular"}, {"number": 4, "type": "regular"}
                ]}
            ],
            "total_seats": 8,
            "screen": "center"
        }'::jsonb
    ) ON CONFLICT (id) DO NOTHING;

-- Movies ---------------------------------------------------------------------
INSERT INTO movies (id, name, description, duration_in_mins, trailer_url, genre, pg_rating, experience_types, poster_image_url)
VALUES
    (
        '30000000-0000-4000-8000-000000000001',
        'Inception',
        'A thief who steals corporate secrets through the use of dream-sharing technology is given the inverse task of planting an idea into the mind of a C.E.O.',
        148,
        'https://www.youtube.com/watch?v=YoHD9XEInc0',
        '["Action", "Sci-Fi"]',
        'PG-13',
        '["2D", "3D"]',
        'https://placehold.co/400x600?text=Inception'
    ),
    (
        '30000000-0000-4000-8000-000000000002',
        'The Godfather',
        'The aging patriarch of an organized crime dynasty transfers control of his clandestine empire to his reluctant son.',
        175,
        'https://www.youtube.com/watch?v=sY1S34973zA',
        '["Crime", "Drama"]',
        'R',
        '["2D"]',
        'https://placehold.co/400x600?text=The+Godfather'
    ),
    (
        '30000000-0000-4000-8000-000000000003',
        'Superbad',
        'Two co-dependent high school seniors are forced to deal with separation anxiety after their plan to stage a booze-fueled party goes awry.',
        113,
        'https://www.youtube.com/watch?v=4eaZ_4850Uk',
        '["Comedy"]',
        'R',
        '["2D", "IMAX"]',
        'https://placehold.co/400x600?text=Superbad'
    ),
    (
        '30000000-0000-4000-8000-000000000004',
        'Parasite',
        'Greed and class discrimination threaten the newly formed symbiotic relationship between the wealthy Park family and the destitute Kim clan.',
        132,
        'https://www.youtube.com/watch?v=5xH0HfJHsaY',
        '["Thriller", "Drama"]',
        'R',
        '["2D"]',
        'https://placehold.co/400x600?text=Parasite'
    ) ON CONFLICT (id) DO NOTHING;

-- Showtimes ------------------------------------------------------------------
INSERT INTO show_times (id, start_time, price, description, price_currency, movie_id, cinema_id, experience_type, start_date, end_date)
VALUES
    (
        '40000000-0000-4000-8000-000000000001',
        '14:00',
        25000,
        'Matinee',
        'UGX',
        '30000000-0000-4000-8000-000000000001',
        '20000000-0000-4000-8000-000000000001',
        '2D',
        CURRENT_DATE,
        CURRENT_DATE + INTERVAL '30 days'
    ),
    (
        '40000000-0000-4000-8000-000000000002',
        '19:30',
        30000,
        'Evening',
        'UGX',
        '30000000-0000-4000-8000-000000000001',
        '20000000-0000-4000-8000-000000000001',
        '3D',
        CURRENT_DATE,
        CURRENT_DATE + INTERVAL '30 days'
    ),
    (
        '40000000-0000-4000-8000-000000000003',
        '21:00',
        35000,
        'Late Show',
        'UGX',
        '30000000-0000-4000-8000-000000000002',
        '20000000-0000-4000-8000-000000000001',
        '2D',
        CURRENT_DATE,
        CURRENT_DATE + INTERVAL '30 days'
    ),
    (
        '40000000-0000-4000-8000-000000000004',
        '20:00',
        50000,
        'Premium VIP',
        'UGX',
        '30000000-0000-4000-8000-000000000003',
        '20000000-0000-4000-8000-000000000002',
        'IMAX',
        CURRENT_DATE,
        CURRENT_DATE + INTERVAL '30 days'
    ),
    (
        '40000000-0000-4000-8000-000000000005',
        '18:00',
        20000,
        'Standard',
        'UGX',
        '30000000-0000-4000-8000-000000000004',
        '20000000-0000-4000-8000-000000000003',
        '2D',
        CURRENT_DATE,
        CURRENT_DATE + INTERVAL '30 days'
    ) ON CONFLICT (id) DO NOTHING;

-- Reservations ---------------------------------------------------------------
INSERT INTO reservations (id, show_time_id, user_id, seat_no, status, reserved_at)
VALUES
    (
        '50000000-0000-4000-8000-000000000001',
        '40000000-0000-4000-8000-000000000001',
        '00000000-0000-4000-8000-000000000002',
        'A:1',
        'booked',
        NULL
    ),
    (
        '50000000-0000-4000-8000-000000000002',
        '40000000-0000-4000-8000-000000000001',
        '00000000-0000-4000-8000-000000000002',
        'A:2',
        'booked',
        NULL
    ),
    (
        '50000000-0000-4000-8000-000000000003',
        '40000000-0000-4000-8000-000000000001',
        '00000000-0000-4000-8000-000000000002',
        'B:5',
        'booked',
        NULL
    ),
    (
        '50000000-0000-4000-8000-000000000004',
        '40000000-0000-4000-8000-000000000001',
        '00000000-0000-4000-8000-000000000002',
        'B:6',
        'booked',
        NULL
    ),
    (
        '50000000-0000-4000-8000-000000000005',
        '40000000-0000-4000-8000-000000000001',
        '00000000-0000-4000-8000-000000000002',
        'B:3',
        'available',
        NOW()
    ),
    (
        '50000000-0000-4000-8000-000000000006',
        '40000000-0000-4000-8000-000000000004',
        '00000000-0000-4000-8000-000000000002',
        'A:1',
        'booked',
        NULL
    ) ON CONFLICT (id) DO NOTHING;

-- +goose Down
DELETE FROM reservations WHERE id LIKE '50000000-0000-4000-8000-%';
DELETE FROM show_times WHERE id LIKE '40000000-0000-4000-8000-%';
DELETE FROM movies WHERE id LIKE '30000000-0000-4000-8000-%';
DELETE FROM cinemas WHERE id LIKE '20000000-0000-4000-8000-%';
DELETE FROM locations WHERE id LIKE '10000000-0000-4000-8000-%';
DELETE FROM users WHERE id LIKE '00000000-0000-4000-8000-%';
