<div align="center">

<h1>🧪 Chiral Carbon Captcha (Go)</h1>

<p>
  <b>A lightweight CAPTCHA service powered by organic chemistry.</b><br>
  Identify chiral carbon atoms in randomly selected molecules. 🔬
</p>

<p>
  <a href="README.md">🇺🇸 English</a> · 
  <a href="zh_README.md">🇨🇳 中文</a>
</p>

<p>
  <img src="https://img.shields.io/github/go-mod/go-version/MEMLTS/ChiralCarbon_Captcha?logo=go&logoColor=white&label=Go&color=00ADD8" alt="Go Version">
  <img src="https://img.shields.io/github/license/MEMLTS/ChiralCarbon_Captcha?color=blue" alt="License">
  <img src="https://img.shields.io/github/last-commit/MEMLTS/ChiralCarbon_Captcha" alt="Last Commit">
  <img src="https://img.shields.io/github/repo-size/MEMLTS/ChiralCarbon_Captcha" alt="Repo Size">
  <img src="https://img.shields.io/github/stars/MEMLTS/ChiralCarbon_Captcha?style=social" alt="Stars">
</p>

<img src="https://kimi-web-img.moonshot.cn/prod-data/online-image/search-upload/11e53db9bb26c91f9f04b7d45ea6004f.png" alt="Captcha Preview" width="640">

</div>

---

## 📑 Table of Contents

- [✨ Features](#-features)
- [🚀 Quick Start](#-quick-start)
- [⚙️ Configuration](#️-configuration)
- [📡 API Reference](#-api-reference)
  - [Endpoint](#endpoint)
  - [Request](#request)
  - [Response](#response)
  - [Examples](#examples)
- [🧬 How It Works](#-how-it-works)
  - [What is a Chiral Carbon?](#what-is-a-chiral-carbon)
  - [Grid System](#grid-system)
- [🧪 Molecule Assets](#-molecule-assets)
  - [Data Source](#data-source)
  - [Adding Custom Molecules](#adding-custom-molecules)
- [📁 Project Structure](#-project-structure)
- [🧪 Testing](#-testing)
- [🔨 Building](#-building)
- [🙏 Acknowledgements](#-acknowledgements)
- [📄 License](#-license)

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🎲 **Random Molecule** | 11,000+ MDL MOL files sourced from NCBI PubChem. |
| 🔍 **Auto Detection** | CIP-like graph-chain comparison to find chiral carbons. |
| 🖼️ **PNG Rendering** | Bonds, atoms, implicit H, charges, and a 5×3 grid overlay. |
| 🔌 **Drop-in Replacement** | JSON API contract compatible with the original Java backend. |
| ⚡ **Zero Dependencies** | Single static binary — no JVM, no Skija, no `libstdc++` issues. |

> 💡 **Go vs Java**  
> The [original Java implementation](https://github.com/leafLeaf9/chiral-carbon-captcha) requires JDK 11 + JetBrains Skija + a compatible `libstdc++` (Ubuntu works, CentOS 7 often fails).  
> The Go version compiles to **one self-contained binary** that runs anywhere.

---

## 🚀 Quick Start

### Requirements

- [Go](https://go.dev/dl/) **1.22+**
- `git`

### Run

```bash
# Clone
git clone https://github.com/MEMLTS/ChiralCarbon_Captcha.git
cd ChiralCarbon_Captcha

# Run
go run ./cmd/server
```

The server starts on **http://localhost:9999** 🎉

---

## ⚙️ Configuration

| Environment Variable | Default | Description |
|----------------------|---------|-------------|
| `PORT`               | `9999`  | HTTP port |

```bash
# PowerShell
$env:PORT="8080"; go run ./cmd/server

# Linux / macOS
PORT=8080 go run ./cmd/server
```

---

## 📡 API Reference

### Endpoint

```http
POST /captcha/chiralCarbon/getChiralCarbonCaptcha
```

> Only `POST` is accepted. Other methods → `405 Method Not Allowed`.

### Request

**Headers**

```
Content-Type: application/json
```

**Body**

```json
{
  "hint": true,
  "answer": true
}
```

| Field   | Type    | Required | Description |
|---------|---------|----------|-------------|
| `hint`  | boolean | No       | Mark chiral carbons with `*` on the image. |
| `answer`| boolean | No       | Return the correct grid regions. |

### Response

**✅ Success – `200 OK`**

```json
{
  "status": true,
  "code": 200,
  "message": "success",
  "data": {
    "data": {
      "regions": ["A1", "C2", "E3"],
      "cid": 500013,
      "base64": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA..."
    }
  }
}
```

| Path                | Type     | Description |
|---------------------|----------|-------------|
| `data.data.regions` | string[] | Grid cells containing chiral carbons (sorted). Empty when `answer=false`. |
| `data.data.cid`     | int64    | Compound ID from the `.mol` filename. |
| `data.data.base64`  | string   | Base64-encoded PNG (`data:image/png;base64,…`). |

**❌ Error – `400 Bad Request`**

```json
{ "status": false, "code": 400, "message": "bad request", "data": {} }
```

**❌ Error – `500 Internal Server Error`**

```json
{ "status": false, "code": 500, "message": "error", "data": {} }
```

### Examples

#### 1. Challenge mode (image only)

```powershell
$body = '{"hint":false,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 2. Hint mode (show `*`, no answer)

```powershell
$body = '{"hint":true,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 3. Answer mode (teacher / validation)

```powershell
$body = '{"hint":true,"answer":true}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 4. cURL

```bash
curl -X POST http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha \
  -H "Content-Type: application/json" \
  -d '{"hint":true,"answer":true}'
```

---

## 🧬 How It Works

### What is a Chiral Carbon?

A **chiral carbon** (chiral center / stereocenter) is a carbon atom bonded to **four different substituents**. Because of tetrahedral geometry, swapping any two groups creates a non-superimposable mirror image (enantiomer).

This service classifies a carbon as chiral when **all** of the following hold:

1. Element is **C**.
2. It has **only single bonds**.
3. It is attached to **four distinct chains**. The algorithm walks the molecular graph and compares substituent trees; if any two branches are identical, the carbon is **not** chiral.

Implicit hydrogens are treated as a valid substituent: a carbon with three heavy-atom neighbors and one implicit H is still a candidate if the three heavy branches are all different.

### Grid System

Every image uses a fixed **5 columns × 3 rows** grid:

- Columns: **A – E** (left → right)
- Rows: **1 – 3** (top → bottom)

A chiral carbon in column *A*, row *1* is reported as `"A1"`. Multiple chiral carbons in the same cell are deduplicated in the `regions` array.

---

## 🧪 Molecule Assets

### Data Source

All built-in `.mol` files originate from **NCBI PubChem**:

```
https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/
```

The original Java project downloaded the full SDF archives, split them into individual `.mol` files, and filtered to keep only molecules containing at least one chiral carbon. This Go port preserves the same filtered collection (**11,000+ files**).

### Adding Custom Molecules

1. Prepare **MDL MOL files** (`.mol`).
2. Copy them into `assets/mol/`.
3. Re-build (`go build ./cmd/server`).

> 📦 If you have **SDF files**, you can use the [original Java project](https://github.com/leafLeaf9/chiral-carbon-captcha)'s utilities (`SdfUtilsTests#splitSDFFile` and `filterChiralFiles`) to split and filter them, then move the resulting `.mol` files into `assets/mol/`.

---

## 📁 Project Structure

```
ChiralCarbon_Captcha/
├── 📂 assets/
│   ├── 📂 mol/              # 11,000+ embedded MDL MOL files
│   ├── 📂 ttf/              # Font assets
│   └── 📄 embed.go          # Go embed FS
├── 📂 cmd/
│   └── 📂 server/
│       └── 📄 main.go       # HTTP server entrypoint
├── 📂 internal/
│   ├── 📂 captcha/          # Business logic (random pick, region mapping)
│   ├── 📂 chiral/           # Chiral-carbon detection algorithm
│   ├── 📂 httpapi/          # HTTP handler & JSON wrapper
│   ├── 📂 mol/              # MOL parser & molecule model
│   └── 📂 render/           # PNG rasterizer
├── 📄 go.mod
├── 📄 README.md             # 🇺🇸 This file
└── 📄 zh_README.md          # 🇨🇳 中文文档
```

---

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Verbose + coverage
go test -v -cover ./...
```

---

## 🔨 Building

```bash
# Windows
go build -o chiral-carbon-captcha.exe ./cmd/server

# Linux (cross-compile from Windows)
GOOS=linux GOARCH=amd64 go build -o chiral-carbon-captcha ./cmd/server
```

> The resulting binary embeds all molecule assets via `//go:embed`. No external files are needed at runtime.

---

## 🙏 Acknowledgements

- 🏗️ Original Java implementation: [leafLeaf9/chiral-carbon-captcha](https://github.com/leafLeaf9/chiral-carbon-captcha)
- 🧬 Molecule data: [NCBI PubChem](https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/)
- 📎 Referenced by original project: [cinit/NeoAuthBotPlugin](https://github.com/cinit/NeoAuthBotPlugin)

---

## 📄 License

This project is licensed under the [MIT License](LICENSE).

<p align="center">
  <sub>Built with 🧪 and 💻 by <a href="https://github.com/MEMLTS">MEMLTS</a></sub>
</p>
