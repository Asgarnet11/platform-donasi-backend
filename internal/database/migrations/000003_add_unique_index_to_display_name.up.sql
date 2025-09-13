-- Menambahkan index unik, pastikan tidak ada display_name yang duplikat sebelum menjalankan ini
CREATE UNIQUE INDEX "idx_users_display_name" ON "users" ("display_name");

-- Mengubah kolom agar wajib diisi (opsional, tapi disarankan untuk halaman publik)
ALTER TABLE "users" ALTER COLUMN "display_name" SET NOT NULL;