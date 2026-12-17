-- Menambahkan dukungan konten Demo pada katalog game.
-- Demo adalah entri Game tersendiri dengan content_type = 'demo' dan
-- base_game_id yang menunjuk ke game utama (content_type = 'full').
-- Unik pada base_game_id membatasi satu Demo untuk setiap game utama
-- (MySQL mengizinkan beberapa nilai NULL pada unique index, sehingga
-- banyak game penuh tetap dapat memiliki base_game_id NULL).
-- Kepemilikan Demo tetap memakai tabel game_libraries yang sudah ada:
-- baris library menunjuk ke ID Game Demo, bukan ke ID game utama.
--
-- Catatan: ON DELETE CASCADE menghapus baris Demo bila game utamanya
-- dihapus permanen. Baris GameLibrary yang menunjuk ke Demo tersebut
-- tidak memiliki foreign key di skema proyek ini dan perlu ditangani
-- secara terpisah oleh alur aplikasi/admin.

ALTER TABLE games
    ADD COLUMN content_type VARCHAR(20) NOT NULL DEFAULT 'full',
    ADD COLUMN base_game_id BIGINT UNSIGNED NULL,
    ADD KEY idx_games_content_type (content_type),
    ADD UNIQUE KEY idx_games_base_game_id (base_game_id),
    ADD CONSTRAINT fk_games_base_game
        FOREIGN KEY (base_game_id) REFERENCES games(id) ON DELETE CASCADE;
