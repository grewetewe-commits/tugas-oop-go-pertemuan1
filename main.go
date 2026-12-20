package main

import (
    "fmt"
    "praktikum/toko"
)

func main() {
    pedang, _ := toko.NewItem("Iron Sword", 150, 5)
    potion, _ := toko.NewItem("Super Potion", 50, 2)

    fmt.Printf("Stok Awal -> %s: %d | %s: %d\n\n", pedang.Nama(), pedang.Stok(), potion.Nama(), potion.Stok())

    trx1, _ := toko.NewTransaksi("Player_Budi")
    if err := trx1.TambahItem(pedang, 2); err != nil {
        fmt.Println("Error:", err)
    }
    if err := trx1.TambahItem(potion, 1); err != nil {
        fmt.Println("Error:", err)
    }
    fmt.Println(trx1.CetakStruk())

    trx2, _ := toko.NewTransaksi("Player_Andi")
    fmt.Println("Mencoba membeli 3 Super Potion...")
    if err := trx2.TambahItem(potion, 3); err != nil {
        fmt.Println("Transaksi Ditolak:", err)
    }

    fmt.Printf("\nStok Akhir -> %s: %d | %s: %d\n", pedang.Nama(), pedang.Stok(), potion.Nama(), potion.Stok())
}
