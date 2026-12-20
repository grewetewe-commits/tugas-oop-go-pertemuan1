package toko

import "errors"

type Item struct {
    nama  string
    harga int
    stok  int
}

func NewItem(nama string, harga int, stok int) (*Item, error) {
    if nama == "" {
        return nil, errors.New("nama item tidak boleh kosong")
    }
    if harga < 0 {
        return nil, errors.New("harga item tidak boleh negatif")
    }
    if stok < 0 {
        return nil, errors.New("stok awal tidak boleh negatif")
    }

    return &Item{
        nama:  nama,
        harga: harga,
        stok:  stok,
    }, nil
}

func (i Item) Nama() string { return i.nama }
func (i Item) Harga() int   { return i.harga }
func (i Item) Stok() int    { return i.stok }

func (i *Item) KurangiStok(jumlah int) error {
    if jumlah <= 0 {
        return errors.New("jumlah pembelian minimal 1")
    }
    if i.stok < jumlah {
        return errors.New("stok item tidak mencukupi")
    }
    i.stok -= jumlah
    return nil
}
