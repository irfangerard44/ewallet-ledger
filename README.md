# Wallet Backend Mini (Dompet Digital Sederhana)

## Deskripsi
Backend dompet digital sederhana dengan fitur:
- Registrasi & login user (JWT authentication)
- Top-up saldo, transfer antar user, withdraw
- Cek saldo dan history transaksi
- Double-entry ledger untuk rekonsiliasi

Transaksi pada sistem ini sudah menerapkan **prinsip ACID**, sehingga memastikan keandalan, konsistensi, dan keamanan data.

Dibangun menggunakan **Go** dan **PostgreSQL/MySQL**, didokumentasikan dengan **Swagger/OpenAPI**.

---

## Fitur

### Users
- **Register**: buat akun baru
- **Login**: autentikasi JWT

### Wallet
- **Top-up saldo**
- **Transfer antar user**
- **Withdraw saldo**
- **Cek saldo**
- **History transaksi** dengan pagination

### Ledger
- Setiap transaksi memiliki **debit & credit**
- Ledger disimpan di database untuk rekonsiliasi

---

## Teknologi
- Go
- PostgreSQL / MySQL
- Swagger/OpenAPI

---
## Database Schema
Schema database tersedia di folder [schema database](pkg/db/schema/ewallet-ledger.sql).

ERD (Entity Relationship Diagram) dapat dilihat di folder [erd](pkg/db/schema/ewallet-ledger.png).


