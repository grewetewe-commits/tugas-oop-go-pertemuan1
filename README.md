# Tugas Pertemuan 1: Struct, Method, dan Enkapsulasi
**Studi Kasus:** Sistem Transaksi & Manajemen Stok Item Game Roblox (Coin)

## Catatan Eksperimen Langkah C
- **Percobaan 1 (Mengubah \pedang.stok = -5\ di \main.go\):** Gagal kompilasi dengan pesan error \./main.go:10:8: pedang.stok undefined (cannot refer to unexported field stok in struct type toko.Item)\.
- **Percobaan 2 (Menyalin struct \Item\ ke \main.go\ / package \main\):** Berhasil dijalankan tanpa error dan \stok\ berubah menjadi \-5\.
- **Kesimpulan:** Enkapsulasi di Go berlaku **per package**, bukan per struct. Field huruf kecil (*unexported*) hanya terlindungi dari akses luar package.
