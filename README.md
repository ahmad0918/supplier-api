# SUPPLIER-API

## 📝 Overview

**SUPPLIER-API** is a backend service designed to manage supplier data, including creation, retrieval, and filtering of supplier records.  
This project is built with **Go** and uses **PostgreSQL** as its database.

---


## 🚀 How to Run

### 1. Set Local Environment Variable

Before running the project, you must set the local environment variable `DATABASE_DSN` to configure the database connection.

In PowerShell, use the following command:

```powershell
$env:DATABASE_DSN="host=localhost user=postgres password=12345 dbname=postgres sslmode=disable"
```

To check the current value of the environment variable, run:

```powershell
echo $env:DATABASE_DSN
```

### 2. Create Supplier Table (DDL)

Run the following SQL script to create the suppliers table and necessary indexes:

```scrip
-- Insert mock data
INSERT INTO suppliers (code, name, address, contact, status, avg_cost, created_at, updated_at)
VALUES
('STRM', 'PT Setroom Indonesia', 'Jakarta, Indonesia', 'Albert Einstein', 'Active', 320300000, now() - interval '400 days', now() - interval '30 days'),
('SKSK', 'PT Suka Suka', 'Bandung, Indonesia', 'James Lee', 'In Progress', 150000000, now() - interval '200 days', now() - interval '10 days'),
('ARB',  'PT Angin Ribut', 'Denpasar, Indonesia', 'Maria Chen', 'Blocked', 50000000, now() - interval '30 days', now());

-- Additional data for summary and filter testing
INSERT INTO suppliers (code, name, address, contact, status, avg_cost, created_at, updated_at)
VALUES
('MKM1', 'PT Makmur Sentosa', 'Surabaya, Indonesia', 'Budi Santoso', 'Active', 250000000, now() - interval '5 days', now() - interval '2 days'),
('BLIB', 'PT Blibli Jaya', 'Medan, Indonesia', 'Andi Wijaya', 'Active', 100000000, now() - interval '20 days', now() - interval '1 day'),
('TSKM', 'PT Tasik Makmur', 'Tasikmalaya, Indonesia', 'Siti Aminah', 'Blocked', 75000000, now() - interval '300 days', now() - interval '250 days'),
('GNGM', 'PT Gunung Mas', 'Yogyakarta, Indonesia', 'Rahmat Hidayat', 'In Progress', 125000000, now() - interval '100 days', now() - interval '50 days'),
('SMGT', 'PT Semangat Baru', 'Balikpapan, Indonesia', 'Clara Adi', 'Active', 200000000, now() - interval '60 days', now() - interval '40 days');
```

### 3. Insert Seeder Data

To populate the table with initial mock data, run the following SQL queries:

```scrip
-- Insert mock data
INSERT INTO suppliers (code, name, address, contact, status, avg_cost, created_at, updated_at)
VALUES
('STRM', 'PT Setroom Indonesia', 'Jakarta, Indonesia', 'Albert Einstein', 'Active', 320300000, now() - interval '400 days', now() - interval '30 days'),
('SKSK', 'PT Suka Suka', 'Bandung, Indonesia', 'James Lee', 'In Progress', 150000000, now() - interval '200 days', now() - interval '10 days'),
('ARB',  'PT Angin Ribut', 'Denpasar, Indonesia', 'Maria Chen', 'Blocked', 50000000, now() - interval '30 days', now());

-- Additional data for summary and filter testing
INSERT INTO suppliers (code, name, address, contact, status, avg_cost, created_at, updated_at)
VALUES
('MKM1', 'PT Makmur Sentosa', 'Surabaya, Indonesia', 'Budi Santoso', 'Active', 250000000, now() - interval '5 days', now() - interval '2 days'),
('BLIB', 'PT Blibli Jaya', 'Medan, Indonesia', 'Andi Wijaya', 'Active', 100000000, now() - interval '20 days', now() - interval '1 day'),
('TSKM', 'PT Tasik Makmur', 'Tasikmalaya, Indonesia', 'Siti Aminah', 'Blocked', 75000000, now() - interval '300 days', now() - interval '250 days'),
('GNGM', 'PT Gunung Mas', 'Yogyakarta, Indonesia', 'Rahmat Hidayat', 'In Progress', 125000000, now() - interval '100 days', now() - interval '50 days'),
('SMGT', 'PT Semangat Baru', 'Balikpapan, Indonesia', 'Clara Adi', 'Active', 200000000, now() - interval '60 days', now() - interval '40 days');
```

### 4. Run the Project

To start the application, use the following command:

```powershell
go run .
```