package toko

import (
    "errors"
    "fmt"
)

type DetailTransaksi struct {
    item   *Item
    jumlah int
}

func (d DetailTransaksi) Subtotal() int {
    return d.item.Harga() * d.jumlah
}

type Transaksi struct {
    namaPemain string
    daftarBeli []DetailTransaksi
    totalCoin  int
}

func NewTransaksi(namaPemain string) (*Transaksi, error) {
    if namaPemain == "" {
        return nil, errors.New("nama pemain tidak boleh kosong")
    }
    return &Transaksi{
        namaPemain: namaPemain,
        daftarBeli: []DetailTransaksi{},
        totalCoin:  0,
    }, nil
}

func (t *Transaksi) TambahItem(item *Item, jumlah int) error {
    if item == nil {
        return errors.New("item tidak valid")
    }
    if err := item.KurangiStok(jumlah); err != nil {
        return fmt.Errorf("gagal membeli %s: %w", item.Nama(), err)
    }

    detail := DetailTransaksi{
        item:   item,
        jumlah: jumlah,
    }
    t.daftarBeli = append(t.daftarBeli, detail)
    t.totalCoin += detail.Subtotal()
    return nil
}

func (t Transaksi) TotalCoin() int { return t.totalCoin }

func (t Transaksi) CetakStruk() string {
    hasil := fmt.Sprintf("=== STRUK TOKO ROBLOX (Pemain: %s) ===\n", t.namaPemain)
    for _, d := range t.daftarBeli {
        hasil += fmt.Sprintf("- %s x%d = %d Coin\n", d.item.Nama(), d.jumlah, d.Subtotal())
    }
    hasil += fmt.Sprintf("Total Bayar: %d Coin\n", t.totalCoin)
    return hasil
}
