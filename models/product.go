package models

import "time"

type Product struct {
	ID            uint       `json:"id"`
	Nama          string    `json:"nama"`
	Harga         int       `json:"harga"`
	Jenis         string    `json:"jenis"`
	TanggalMasuk  time.Time `json:"tanggal_masuk"`
	TanggalKeluar time.Time `json:"tanggal_keluar"`
	Foto          string    `json:"foto"`
	Stok       int       `json:"stok"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
