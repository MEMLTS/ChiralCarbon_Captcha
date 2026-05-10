# 手性碳验证码（Go 版）

基于 Go 实现的化学验证码服务，要求用户从随机抽取的有机分子中找出**手性碳原子**所在的网格区域。系统会生成一张带有坐标网格的分子结构图，用户需要标记出包含手性碳的格子。

> 本项目是 [Java 版手性碳验证码](https://github.com/leafLeaf9/chiral-carbon-captcha) 的 Go 语言重构，保持了原有的请求/响应格式与图片风格，可作为前后端兼容的替换方案。与 Java 版相比，Go 版编译为**单二进制可执行文件**，**无需 JVM、无需 Skija、无需关心 `libstdc++` 版本**，部署更简单。

---

## 目录

- [项目简介](#项目简介)
- [功能特点](#功能特点)
- [环境要求](#环境要求)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [API 文档](#api-文档)
  - [接口地址](#接口地址)
  - [请求参数](#请求参数)
  - [响应格式](#响应格式)
  - [调用示例](#调用示例)
- [工作原理](#工作原理)
  - [什么是手性碳](#什么是手性碳)
  - [网格划分规则](#网格划分规则)
- [分子资源](#分子资源)
  - [数据来源](#数据来源)
  - [自定义扩展分子库](#自定义扩展分子库)
- [项目结构](#项目结构)
- [测试](#测试)
- [编译构建](#编译构建)
- [致谢](#致谢)
- [许可证](#许可证)

---

## 项目简介

服务从内置的 `.mol` 分子库（含 11,000+ 分子）中随机抽取一个分子，自动计算其中哪些碳原子是手性中心，然后渲染出一张二维结构式图片，并在其上叠加 **5 列 × 3 行**的字母数字网格。最终返回 Base64 编码的 PNG 图片，以及正确答案所在的网格区域列表。

| 模式 | 参数设置 | 行为说明 |
|------|----------|----------|
| **挑战模式** | `hint=false`, `answer=false` | 仅返回图片，由用户自行判断手性碳位置。 |
| **提示模式** | `hint=true`, `answer=false` | 在图片中用 `*` 标出手性碳原子，但不返回区域答案。 |
| **答案模式** | `hint=true`, `answer=true` | 既在图片中标注手性碳，又返回正确的网格区域（如 `["A1","C2"]`）。 |

---

## 功能特点

- **随机抽题**：从内置的 MDL MOL 格式分子库（11,000+，来源 NCBI PubChem）中随机抽取题目。
- **自动手性碳识别**：基于分子图链式比较算法（类 CIP 规则），判断碳原子是否为手性中心。
- **PNG 图片渲染**：支持化学键、原子标签、隐式氢、电荷及网格叠加绘制。
- **兼容 Java 版接口**：请求和响应格式与原版 Java 服务保持一致，可直接替换。
- **单二进制文件**：所有分子资源均通过 Go embed 嵌入，无需 JVM、Skija 等外部依赖。

---

## 环境要求

- [Go](https://go.dev/dl/) **1.22+**（`go.mod` 中声明为 `1.26.2`，使用较新的 Go 工具链即可）。
- `git`（用于克隆仓库）。

> **为什么选择 Go 版而非原版 Java？**  
> 原版 Java 实现依赖 JDK 11、JetBrains Skija 图形库以及兼容的 `libstdc++`（Ubuntu 通常可用，但 CentOS 7 等旧系统因 GCC 版本过低容易报错）。Go 版完全消除了这些依赖，可交叉编译为单个静态二进制文件，在任何主流操作系统上直接运行。

---

## 快速开始

```powershell
# 1. 克隆仓库
git clone https://github.com/your-org/chiral-carbon-captcha.git
cd chiral-carbon-captcha

# 2. 直接运行服务
go run ./cmd/server
```

服务默认监听 **http://localhost:9999**。

---

## 配置说明

| 环境变量 | 默认值 | 说明 |
|----------|--------|------|
| `PORT`   | `9999` | HTTP 服务端口。 |

在 PowerShell 中更换端口示例：

```powershell
$env:PORT = "8080"
go run ./cmd/server
```

在 Linux / macOS 中：

```bash
PORT=8080 go run ./cmd/server
```

---

## API 文档

### 接口地址

```text
POST /captcha/chiralCarbon/getChiralCarbonCaptcha
```

仅支持 `POST` 方法，其他方法将返回 `405 Method Not Allowed`。

### 请求参数

**请求头**

| 头部字段         | 值                 |
|------------------|--------------------|
| `Content-Type`   | `application/json` |

**请求体**

```json
{
  "hint": true,
  "answer": true
}
```

| 字段     | 类型    | 是否必填 | 说明 |
|----------|---------|----------|------|
| `hint`   | boolean | 否       | 为 `true` 时，在生成的图片中用手性碳标记 `*` 提示用户。 |
| `answer` | boolean | 否       | 为 `true` 时，响应中的 `regions` 字段会返回正确答案的网格区域列表。 |

### 响应格式

**成功 – `200 OK`**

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
| `data.data.regions` | string[] | 包含至少一个手性碳的网格区域列表（按字典序排序）。当 `answer=false` 时为空数组。 |
| `data.data.cid`     | integer  | 当前抽中的分子编号（取自 `.mol` 文件名）。 |
| `data.data.base64`  | string   | Base64 编码的 PNG 图片数据 URI（格式为 `data:image/png;base64,…`）。 |

**错误 – `400 Bad Request`**

请求体不是合法 JSON 时返回：

```json
{
  "status": false,
  "code": 400,
  "message": "bad request",
  "data": {}
}
```

**错误 – `500 Internal Server Error`**

服务内部异常（如缺少分子资源、渲染失败等）时返回：

```json
{
  "status": false,
  "code": 500,
  "message": "error",
  "data": {}
}
```

### 调用示例

#### 1. 获取挑战图片（无提示、无答案）

```powershell
$body = '{"hint":false,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 2. 获取带提示的图片（标注手性碳，但不返回答案）

```powershell
$body = '{"hint":true,"answer":false}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 3. 获取完整答案（教师/校验模式）

```powershell
$body = '{"hint":true,"answer":true}'
Invoke-RestMethod -Uri http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha -Method POST -Body $body -ContentType 'application/json'
```

#### 4. cURL 示例

```bash
curl -X POST http://localhost:9999/captcha/chiralCarbon/getChiralCarbonCaptcha \
  -H "Content-Type: application/json" \
  -d '{"hint":true,"answer":true}'
```

---

## 工作原理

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

## 分子资源

### 数据来源

内置的分子文件来源于 **NCBI PubChem** 数据库：

```
https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/
```

原版 Java 项目下载了完整的 SDF 压缩包，将其拆分为独立的 `.mol` 文件，并过滤保留仅包含至少一个手性碳的分子。Go 版沿用了同一套过滤后的 `.mol` 集合（11,000+ 文件）。

### 自定义扩展分子库

如需使用自己的分子结构扩展题库：

1. 准备或生成 **MDL MOL 格式** 的 `.mol` 文件。
2. 将其放入 `assets/mol/` 目录。
3. 重新编译二进制文件（`go build ./cmd/server`）。

> 如果你拥有 PubChem 或其他来源的 **SDF 文件**，可以借助[原版 Java 项目](https://github.com/leafLeaf9/chiral-carbon-captcha)提供的工具（`SdfUtilsTests#splitSDFFile` 和 `filterChiralFiles`）将 SDF 拆分为 `.mol` 并筛选出含手性碳的分子，然后把结果文件拷贝到本项目的 `assets/mol/` 目录下即可。

---

## 项目结构

```
chiral-carbon-captcha/
├── assets/
│   ├── mol/              # 内嵌的 MDL MOL 分子结构文件（11,000+）
│   ├── ttf/              # 字体资源
│   └── embed.go          # Go embed 文件系统配置
├── cmd/
│   └── server/
│       └── main.go       # HTTP 服务入口
├── internal/
│   ├── captcha/          # 业务逻辑：随机抽题、区域映射
│   ├── chiral/           # 手性碳检测算法
│   ├── httpapi/          # HTTP 处理器与 JSON 包装
│   ├── mol/              # MOL 文件解析器与分子模型
│   └── render/           # PNG 光栅化绘制（化学键、原子、网格）
├── go.mod
├── README.md             # English documentation
└── zh_README.md          # 中文文档（本文档）
```

---

## 测试

运行全部单元测试：

```powershell
go test ./...
```

带详细输出与覆盖率报告：

```powershell
go test -v -cover ./...
```

---

## 编译构建

编译为可执行文件：

```powershell
go build -o chiral-carbon-captcha.exe ./cmd/server
```

跨平台编译（Linux）：

```powershell
$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o chiral-carbon-captcha ./cmd/server
```

编译后的二进制文件已包含所有分子资源，运行时无需额外文件。

---

## 致谢

- 原版 Java 实现：[leafLeaf9/chiral-carbon-captcha](https://github.com/leafLeaf9/chiral-carbon-captcha)
- 分子数据来源：[NCBI PubChem](https://ftp.ncbi.nlm.nih.gov/pubchem/Compound/CURRENT-Full/SDF/)
- 原版项目引用：[cinit/NeoAuthBotPlugin](https://github.com/cinit/NeoAuthBotPlugin)

---

## 许可证

MIT © Contributors
