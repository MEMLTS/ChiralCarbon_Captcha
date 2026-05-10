# Chiral Carbon Captcha (Go)

A Go-based CAPTCHA service that challenges users to identify **chiral carbon atoms** in randomly selected organic molecules. It generates a molecular structure image overlaid with a labeled grid; the user's task is to mark the grid cells containing chiral carbons.

> This is a Go re-implementation of the original [Java chiral-carbon-captcha](https://github.com/leafLeaf9/chiral-carbon-captcha), keeping the same request/response contract and image style. Compared to the Java version, the Go build produces a **single native binary** with **no JVM, no Skija, and no external native libraries** required at runtime.

---

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [API Reference](#api-reference)
  - [Endpoint](#endpoint)
  - [Request](#request)
  - [Response](#response)
  - [Examples](#examples)
- [How It Works](#how-it-works)
  - [What is a Chiral Carbon?](#what-is-a-chiral-carbon)
  - [Grid System](#grid-system)
- [Molecule Assets](#molecule-assets)
  - [Data Source](#data-source)
  - [Adding Custom Molecules](#adding-custom-molecules)
- [Project Structure](#project-structure)
- [Testing](#testing)
- [Building](#building)
- [Acknowledgements](#acknowledgements)
- [License](#license)

---

## Overview

The service randomly picks a molecule from the embedded `.mol` asset library (11,000+ molecules), computes which carbon atoms are chiral centers, renders a 2-D structural formula with a 5×3 grid overlay, and returns the result as a Base64-encoded PNG together with the correct grid regions.

| Mode | Behavior |
|------|----------|
| **Challenge** (`hint=false`, `answer=false`) | Returns only the image. The client must ask the user to identify chiral-carbon cells. |
| **Hint** (`hint=true`, `answer=false`) | Highlights every chiral carbon with a `*` marker on the image, but does **not** reveal the grid cells. |
| **Answer** (`hint=true`, `answer=true`) | Returns both the hinted image **and** the list of correct grid regions (e.g. `["A1","C2"]`). |

---

## Features

- **Random molecule selection** from a built-in library of 11,000+ MDL MOL files sourced from NCBI PubChem.
- **Automatic chiral-carbon detection** using graph-chain comparison (CIP-like distinct-substituent check).
- **PNG rendering** with bond lines, atom labels, implicit hydrogens, charges, and grid overlay.
- **Java-compatible JSON wrapper** – drop-in replacement for the original Java backend.
- **Lightweight** – single binary, no external runtime dependencies (no JVM, no Skija, no `libstdc++` version headaches).

---

## Prerequisites

- [Go](https://go.dev/dl/) **1.22+** (the module declares `go 1.26.2`; any recent Go toolchain will work).
- `git` (to clone the repository).

> **Why Go over the original Java version?**  
> The original Java implementation requires JDK 11, the JetBrains Skija graphics library, and a compatible `libstdc++` (e.g., Ubuntu works well, but CentOS 7 may fail due to an old GCC). The Go version eliminates all of these dependencies and cross-compiles to a single static binary.

---

## Quick Start

```powershell
# 1. Clone the repository
git clone https://github.com/your-org/chiral-carbon-captcha.git
cd chiral-carbon-captcha

# 2. Run the server
go run ./cmd/server
```

The service listens on **http://localhost:9999** by default.

---

## Configuration

| Environment Variable | Default | Description |
|----------------------|---------|-------------|
| `PORT`               | `9999`  | HTTP port the server binds to. |

Example – run on port 8080:

```powershell
$env:PORT = "8080"
go run ./cmd/server
```

---

## API Reference

### Endpoint

```text
POST /captcha/chiralCarbon/getChiralCarbonCaptcha
```

Only `POST` is accepted; other methods receive `405 Method Not Allowed`.

### Request

**Headers**

| Header           | Value              |
|------------------|--------------------|
| `Content-Type`   | `application/json` |

**Body**

```json
{
  "hint": true,
  "answer": true
}
```

| Field   | Type    | Required | Description |
|---------|---------|----------|-------------|
| `hint`  | boolean | No       | If `true`, chiral carbons are marked with `*` on the generated image. |
| `answer`| boolean | No       | If `true`, the `regions` array in the response contains the correct grid cells. |

### Response

**Success – `200 OK`**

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
| `data.data.regions` | string[] | Grid cells that contain at least one chiral carbon (sorted lexicographically). Empty when `answer=false`. |
| `data.data.cid`     | integer  | Compound ID of the selected molecule (taken from the `.mol` filename). |
| `data.data.base64`  | string   | PNG image encoded as a Base64 data URI (`data:image/png;base64,…`). |

**Error – `400 Bad Request`**

Returned when the request body is not valid JSON.

```json
{
  "status": false,
  "code": 400,
  "message": "bad request",
  "data": {}
}
```

**Error – `500 Internal Server Error`**

Returned on unexpected failures (e.g., missing molecule assets, rendering error).

```json
{
  "status": false,
  "code": 500,
  "message": "error",
  "data": {}
}
```

### Examples

#### 1. Get a challenge (image only)

```powershell
$body = '{"hint":false,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 2. Get an image with hints (no answer)

```powershell
$body = '{"hint":true,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 3. Get full answer (teacher / validation mode)

```powershell
$body = '{"hint":true,"answer":true}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 4. cURL example

```bash
curl -X POST http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha \
  -H "Content-Type: application/json" \
  -d '{"hint":true,"answer":true}'
```

---

## How It Works

### What is a Chiral Carbon?

A **chiral carbon** (or *chiral center*, *stereocenter*) is a carbon atom bonded to **four different substituents**. Because of the tetrahedral geometry, swapping any two groups produces a non-superimposable mirror image (an enantiomer).

In this service a carbon atom is classified as chiral when **all** of the following hold:

1. The element is **C**.
2. It has **only single bonds** (no double or triple bonds).
3. It is attached to **four distinct chains** (the algorithm walks the molecular graph and compares the substituent trees; if any two branches are identical, the carbon is **not** chiral).

Hydrogen atoms are treated implicitly: a carbon with three heavy-atom neighbors and one implicit hydrogen is still a candidate if the three heavy branches are all different.

### Grid System

Each generated image is divided into a fixed **5 columns × 3 rows** grid.

- Columns are labeled **A – E** (left to right).
- Rows are labeled **1 – 3** (top to bottom).

A chiral carbon that falls inside column *A* and row *1* is reported as region `"A1"`. If multiple chiral carbons land in the same cell, that cell appears only once in the `regions` array.

---

## Molecule Assets

### Data Source

The built-in molecule files are sourced from **NCBI PubChem**:

```
https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/
```

The original Java project downloaded the full SDF archives, split them into individual `.mol` files, and filtered to keep only molecules that contain at least one chiral carbon. The Go port retains the same filtered `.mol` collection (11,000+ files).

### Adding Custom Molecules

If you want to extend the molecule library with your own structures:

1. Obtain or create **MDL MOL files** (`.mol`).
2. Drop them into `assets/mol/`.
3. Re-build the binary (`go build ./cmd/server`).

> If you have **SDF files** from PubChem or other sources, you can split them into individual `.mol` records and filter for chiral-containing structures using the tools provided by the [original Java project](https://github.com/leafLeaf9/chiral-carbon-captcha) (`SdfUtilsTests#splitSDFFile` and `filterChiralFiles`), then copy the resulting `.mol` files into `assets/mol/`.

---

## Project Structure

```
chiral-carbon-captcha/
├── assets/
│   ├── mol/              # Embedded MDL MOL molecule files (11,000+)
│   ├── ttf/              # Font assets
│   └── embed.go          # Go embed FS setup
├── cmd/
│   └── server/
│       └── main.go       # HTTP server entry point
├── internal/
│   ├── captcha/          # Business logic: random pick, region mapping
│   ├── chiral/           # Chiral-carbon detection algorithm
│   ├── httpapi/          # HTTP handler & JSON wrapper
│   ├── mol/              # MOL file parser & molecule model
│   └── render/           # PNG rasterizer (bonds, atoms, grid)
├── go.mod
├── README.md
└── zh_README.md          # 中文文档
```

---

## Testing

Run the full test suite:

```powershell
go test ./...
```

Run with verbose output and coverage:

```powershell
go test -v -cover ./...
```

---

## Building

Build a standalone executable:

```powershell
go build -o chiral-carbon-captcha.exe ./cmd/server
```

Cross-compile for Linux:

```powershell
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o chiral-carbon-captcha ./cmd/server
```

The resulting binary embeds all molecule assets; no external data files are needed at runtime.

---

## Acknowledgements

- Original Java implementation: [leafLeaf9/chiral-carbon-captcha](https://github.com/leafLeaf9/chiral-carbon-captcha)
- Molecule data: [NCBI PubChem](https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/)
- Referenced by the original project: [cinit/NeoAuthBotPlugin](https://github.com/cinit/NeoAuthBotPlugin)

---

## License

MIT © Contributors
