# WeKnora Image QA - 知识库问答图片输出模块

从 WeKnora 开源项目中抽离的"知识库问答 + 图片输出"核心功能模块。

## 📋 项目概述

本项目从 Tencent/WeKnora 中精准抽离"知识库问答 + 图片输出"的核心代码，封装为独立可运行的模块。

### 核心特性

- ✅ **知识库检索** - 基于语义向量的文档检索
- ✅ **图片关联输出** - 自动输出与回答相关的图片
- ✅ **多模态信息融合** - 文本内容 + 图片描述 + OCR文本融合
- ✅ **配置化依赖** - 大模型接口、数据库等依赖通过配置文件管理
- ✅ **接口预留** - OCR/VLM/LLM、数据库仅定义接口，不实现具体逻辑
- ✅ **独立运行** - 无冗余依赖，可独立部署运行

## 🎯 核心逻辑

### 图片输出流程

```
用户提问
    ↓
[步骤1] 语义检索知识库
    ↓
[步骤2] 获取相关文档切片
    ↓
[步骤3] 提取切片中的 ImageInfo
    ↓
[步骤4] 信息融合：文本 + 图片描述 + OCR文本
    ↓
[步骤5] 构建增强上下文
    ↓
[步骤6] LLM生成回答
    ↓
[步骤7] 输出回答 + 关联图片
```

### 关键数据结构

```go
// ImageInfo - 图片元数据
type ImageInfo struct {
    URL          string  // 图片URL
    OriginalURL  string  // 原始URL
    StartPos     int     // 在文本中的位置
    EndPos       int     
    Caption      string  // 图片描述（VLM生成）
    OCRText      string  // OCR文本
}

// Chunk - 文档切片
type Chunk struct {
    Content     string    // 文本内容
    ImageInfo   string    // JSON格式的图片信息数组
    // ... 其他字段
}
```

## 🚀 快速开始

### 1. 配置

复制配置模板并填写：

```bash
cp configs/config.yaml.example configs/config.yaml
# 编辑 configs/config.yaml，填写相关配置
```

### 2. 运行示例

```bash
# 单次查询模式
go run cmd/main.go --query "你的问题"

# 交互模式
go run cmd/main.go
```

### 3. 实现预留接口

要在生产环境使用，需要实现以下接口：

- `pkg/interfaces/llm.go` - OCR/VLM/LLM 接口
- `pkg/interfaces/database.go` - 数据库接口

## 📁 项目结构

```
weknora-image-qa/
├── cmd/
│   └── main.go                    # 程序入口（含示例代码）
├── internal/
│   ├── types/
│   │   ├── chunk.go              # Chunk、ImageInfo 类型定义
│   │   └── search.go             # SearchResult、QA 类型定义
│   ├── service/
│   │   ├── fusion.go             # 信息融合核心服务
│   │   └── qa.go                 # 问答服务
│   └── config/
│       └── config.go             # 配置管理
├── pkg/
│   └── interfaces/
│       ├── llm.go                # OCR/VLM/LLM 接口定义
│       └── database.go           # 数据库接口定义
├── configs/
│   └── config.yaml.example       # 配置文件模板（带详细注释）
├── PROJECT_PLAN.md               # 项目规划文档
└── README.md                     # 本文件
```

## ⚙️ 配置说明

配置文件分为以下部分：

1. **应用配置** - 服务端口、日志级别
2. **LLM 配置** - OCR、VLM、LLM 接口配置
3. **数据库配置** - 向量数据库、关系数据库配置
4. **存储配置** - 文件存储配置

详见 [configs/config.yaml.example](./configs/config.yaml.example)

## 🔌 预留接口

### 大模型接口

- **OCRProvider** - 图片文字识别接口
- **VLMProvider** - 视觉语言模型接口（生成图片描述）
- **LLMProvider** - 大语言模型接口（生成回答）

### 数据库接口

- **VectorDatabase** - 向量数据库接口（存储和检索文档向量）
- **RelationalDatabase** - 关系数据库接口（存储文档、图片元数据）

所有接口都只定义了方法签名，没有具体实现。你需要根据自己的技术栈实现这些接口。

## 📝 代码来源

本项目的核心逻辑来自 WeKnora 开源项目：

- **类型定义** - `internal/types/chunk.go`, `internal/types/search.go`
- **信息融合** - `internal/service/fusion.go`（来自 WeKnora 的 `into_chat_message.go`）
- **接口设计** - 遵循 WeKnora 的架构模式

## 🔗 GitHub 托管

### 步骤 1：初始化 Git 仓库

```bash
cd weknora-image-qa
git init
git add .
git commit -m "Initial commit: WeKnora Image QA module"
```

### 步骤 2：创建 GitHub 仓库

1. 访问 https://github.com/new
2. 创建新仓库（建议名称：`weknora-image-qa`）
3. 按照 GitHub 提示推送代码

```bash
git remote add origin https://github.com/xiayang-xiao/weknora-image-qa.git
git branch -M main
git push -u origin main
```

## 📄 许可证

MIT License（与 WeKnora 一致）

## 🙏 致谢

- [Tencent/WeKnora](https://github.com/Tencent/WeKnora) - 原始项目

