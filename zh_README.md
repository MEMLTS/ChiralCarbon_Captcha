<div align="center">

<h1>🧪 手性碳验证码（Go 版）</h1>

<p>
  <b>基于有机化学的轻量级验证码服务。</b><br>
  从随机抽取的有机分子中找出手性碳原子所在的网格区域。 🔬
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

<img src="https://kimi-web-img.moonshot.cn/prod-data/online-image/search-upload/11e53db9bb26c91f9f04b7d45ea6004f.png" alt="验证码预览" width="640">

</div>

---

## 📑 目录

- [✨ 功能特点](#-功能特点)
- [🚀 快速开始](#-快速开始)
- [⚙️ 配置说明](#️-配置说明)
- [📡 API 文档](#-api-文档)
  - [接口地址](#接口地址)
  - [请求参数](#请求参数)
  - [响应格式](#响应格式)
  - [调用示例](#调用示例)
- [🧬 工作原理](#-工作原理)
  - [什么是手性碳](#什么是手性碳)
  - [网格划分规则](#网格划分规则)
- [🧪 分子资源](#-分子资源)
  - [数据来源](#数据来源)
  - [自定义扩展分子库](#自定义扩展分子库)
- [📁 项目结构](#-项目结构)
- [🧪 测试](#-测试)
- [🔨 编译构建](#-编译构建)
- [🙏 致谢](#-致谢)
- [📄 许可证](#-许可证)

---

## ✨ 功能特点

| 特性 | 说明 |
|------|------|
| 🎲 **随机抽题** | 内置 11,000+ 个来自 NCBI PubChem 的 MDL MOL 文件。 |
| 🔍 **自动识别** | 基于类 CIP 规则的分子图链式比较算法检测手性碳。 |
| 🖼️ **PNG 渲染** | 绘制化学键、原子标签、隐式氢、电荷及 5×3 网格叠加。 |
| 🔌 **兼容替换** | 请求/响应格式与原版 Java 后端保持一致，可直接替换。 |
| ⚡ **零依赖** | 单静态二进制文件 — 无需 JVM、Skija、`libstdc++`。 |

> 💡 **Go 版 vs Java 版**  
> [原版 Java 实现](https://github.com/leafLeaf9/chiral-carbon-captcha) 依赖 JDK 11 + JetBrains Skija + 兼容的 `libstdc++`（Ubuntu 通常可用，CentOS 7 等旧系统容易报错）。  
> Go 版编译为**单文件可执行程序**，可在任意主流平台直接运行。

---

## 🚀 快速开始

### 环境要求

- [Go](https://go.dev/dl/) **1.22+**
- `git`

### 运行

```bash
# 克隆仓库
git clone https://github.com/MEMLTS/ChiralCarbon_Captcha.git
cd ChiralCarbon_Captcha

# 运行服务
go run ./cmd/server
```

服务启动后监听 **http://localhost:9999** 🎉

---

## ⚙️ 配置说明

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `PORT`   | `9999` | HTTP 服务端口 |

```bash
# PowerShell
$env:PORT="8080"; go run ./cmd/server

# Linux / macOS
PORT=8080 go run ./cmd/server
```

---

## 📡 API 文档

### 接口地址

```http
POST /captcha/chiralCarbon/getChiralCarbonCaptcha
```

> 仅支持 `POST` 方法，其他方法将返回 `405 Method Not Allowed`。

### 请求参数

**请求头**

```
Content-Type: application/json
```

**请求体**

```json
{
  "hint": true,
  "answer": true
}
```

| 字段     | 类型    | 是否必填 | 说明 |
|----------|---------|----------|------|
| `hint`   | boolean | 否       | 为 `true` 时，在图片中用 `*` 标出手性碳原子。 |
| `answer` | boolean | 否       | 为 `true` 时，返回正确的网格区域列表。 |

### 响应格式

**✅ 成功 – `200 OK`**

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

| 路径                | 类型     | 说明 |
|---------------------|----------|------|
| `data.data.regions` | string[] | 包含至少一个手性碳的网格区域列表（按字典序排序）。`answer=false` 时为空数组。 |
| `data.data.cid`     | int64    | 当前抽中分子的编号（取自 `.mol` 文件名）。 |
| `data.data.base64`  | string   | Base64 编码的 PNG 图片数据 URI（`data:image/png;base64,…`）。 |

**❌ 错误 – `400 Bad Request`**

```json
{ "status": false, "code": 400, "message": "bad request", "data": {} }
```

**❌ 错误 – `500 Internal Server Error`**

```json
{ "status": false, "code": 500, "message": "error", "data": {} }
```

### 调用示例

#### 1. 挑战模式（仅返回图片）

```powershell
$body = '{"hint":false,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 2. 提示模式（标注 `*`，不返回答案）

```powershell
$body = '{"hint":true,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 3. 答案模式（教师/校验）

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

## 🧬 工作原理

### 什么是手性碳

**手性碳**（又称手性中心、不对称碳原子）是指连接了**四个不同取代基**的碳原子。由于其四面体空间构型，任意交换两个取代基都会得到不可重叠的镜像异构体（对映体）。

本服务判定手性碳的逻辑如下（需同时满足）：

1. 原子元素为 **C**（碳）。
2. 该碳原子只含有**单键**（无双键或三键）。
3. 四个支链（取代基）**互不相同**。算法会沿分子图向外逐层比较各支链的结构树；只要有两个支链完全相同，则该碳**不是**手性碳。

隐式氢也会被纳入考量：若一个碳原子连接了 3 个重原子并带有 1 个隐式氢，只要这 3 个重原子支链各不相同，该碳仍可能是手性中心。

### 网格划分规则

生成的每张图片均叠加固定大小的 **5 列 × 3 行** 网格：

- 列从左到右标记为 **A – E**。
- 行从上到下标记为 **1 – 3**。

例如，某个手性碳落在第 A 列、第 1 行，则对应的区域为 `"A1"`。若同一格子内有多个手性碳，该区域在 `regions` 数组中仅出现一次。

---

## 🧪 分子资源

### 数据来源

内置的分子文件来源于 **NCBI PubChem** 数据库：

```
https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/
```

原版 Java 项目下载了完整的 SDF 压缩包，将其拆分为独立的 `.mol` 文件，并过滤保留仅包含至少一个手性碳的分子。Go 版沿用了同一套过滤后的 `.mol` 集合（**11,000+ 文件**）。

### 自定义扩展分子库

如需使用自己的分子结构扩展题库：

1. 准备或生成 **MDL MOL 格式** 的 `.mol` 文件。
2. 将其放入 `assets/mol/` 目录。
3. 重新编译二进制文件（`go build ./cmd/server`）。

> 📦 如果你拥有 PubChem 或其他来源的 **SDF 文件**，可以借助[原版 Java 项目](https://github.com/leafLeaf9/chiral-carbon-captcha)提供的工具（`SdfUtilsTests#splitSDFFile` 和 `filterChiralFiles`）将 SDF 拆分为 `.mol` 并筛选出含手性碳的分子，然后把结果文件拷贝到本项目的 `assets/mol/` 目录下即可。

---

## 📁 项目结构

```
ChiralCarbon_Captcha/
├── 📂 assets/
│   ├── 📂 mol/              # 11,000+ 内嵌 MDL MOL 分子结构文件
│   ├── 📂 ttf/              # 字体资源
│   └── 📄 embed.go          # Go embed 文件系统配置
├── 📂 cmd/
│   └── 📂 server/
│       └── 📄 main.go       # HTTP 服务入口
├── 📂 internal/
│   ├── 📂 captcha/          # 业务逻辑：随机抽题、区域映射
│   ├── 📂 chiral/           # 手性碳检测算法
│   ├── 📂 httpapi/          # HTTP 处理器与 JSON 包装
│   ├── 📂 mol/              # MOL 文件解析器与分子模型
│   └── 📂 render/           # PNG 光栅化绘制（化学键、原子、网格）
├── 📄 go.mod
├── 📄 README.md             # 🇺🇸 English documentation
└── 📄 zh_README.md          # 🇨🇳 中文文档（本文档）
```

---

## 🧪 测试

```bash
# 运行全部测试
go test ./...

# 详细输出 + 覆盖率
go test -v -cover ./...
```

---

## 🔨 编译构建

```bash
# Windows
go build -o chiral-carbon-captcha.exe ./cmd/server

# Linux（从 Windows 交叉编译）
GOOS=linux GOARCH=amd64 go build -o chiral-carbon-captcha ./cmd/server
```

> 编译后的二进制文件通过 `//go:embed` 嵌入了所有分子资源，运行时无需额外数据文件。

---

## 🙏 致谢

- 🏗️ 原版 Java 实现：[leafLeaf9/chiral-carbon-captcha](https://github.com/leafLeaf9/chiral-carbon-captcha)
- 🧬 分子数据来源：[NCBI PubChem](https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/)
- 📎 原版项目引用：[cinit/NeoAuthBotPlugin](https://github.com/cinit/NeoAuthBotPlugin)

---

## 📄 许可证

本项目基于 [MIT 许可证](LICENSE) 开源。

<p align="center">
  <sub>由 <a href="https://github.com/MEMLTS">MEMLTS</a> 用 🧪 和 💻 构建</sub>
</p>
