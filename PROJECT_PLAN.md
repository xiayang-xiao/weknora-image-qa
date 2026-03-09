# 项目规划：WeKnora Image QA 模块

## 项目概述

从 WeKnora 开源项目中抽离"知识库问答 + 图片输出"功能，封装为独立可运行的模块。

## 核心功能

### 1. 数据模型层
- **Chunk 模型** - 文档切片，包含 ImageInfo 字段
- **ImageInfo 模型** - 图片元数据（URL、描述、OCR文本等）
- **SearchResult 模型** - 检索结果

### 2. 核心业务逻辑层
- **检索模块** - 知识库语义检索
- **信息融合模块** - 文本 + 图片信息合并
- **回答生成模块** - 基于上下文生成回答

### 3. 接口定义层
- **大模型接口** - OCR、VLM、LLM 接口定义
- **数据库接口** - 存储和检索接口定义

## 代码来源（WeKnora）

### 核心文件列表

1. **类型定义**
   - `internal/types/chunk.go` - Chunk、ImageInfo 定义
   - `internal/types/search.go` - SearchResult 定义
   - `internal/types/interfaces/knowledge.go` - 服务接口

2. **业务逻辑**
   - `internal/application/service/chat_pipline/into_chat_message.go` - 信息融合核心
   - `internal/agent/tools/knowledge_search.go` - 图片信息输出

3. **配置相关**
   - `internal/config/config.go` - 配置管理

## 工程结构

```
weknora-image-qa/
├── cmd/
│   └── main.go              # 程序入口
├── internal/
│   ├── types/               # 数据类型
│   │   ├── chunk.go
│   │   ├── search.go
│   │   └── interfaces.go
│   ├── service/             # 业务逻辑
│   │   ├── retrieval.go     # 检索服务
│   │   ├── fusion.go        # 信息融合服务
│   │   └── qa.go           # 问答服务
│   └── config/              # 配置
│       └── config.go
├── pkg/                     # 可复用包
│   └── interfaces/          # 接口定义
│       ├── llm.go          # 大模型接口
│       └── database.go     # 数据库接口
├── configs/
│   └── config.yaml.example # 配置模板
├── docs/
│   └── API.md
├── go.mod
└── README.md
```

## 实现步骤

### 阶段一：基础框架
1. 创建项目目录结构
2. 初始化 Go Module
3. 复制核心类型定义

### 阶段二：核心逻辑
1. 实现信息融合逻辑
2. 定义接口（LLM、Database）
3. 实现配置管理

### 阶段三：工程化
1. 创建配置文件模板
2. 编写 README
3. 创建示例代码

### 阶段四：GitHub 托管
1. 初始化 Git 仓库
2. 提交代码
3. 创建 GitHub 仓库（需要用户操作）

## 关键技术点

### 1. ImageInfo 数据结构
```go
type ImageInfo struct {
    URL          string `json:"url"`
    OriginalURL  string `json:"original_url"`
    StartPos     int    `json:"start_pos"`
    EndPos       int    `json:"end_pos"`
    Caption      string `json:"caption"`
    OCRText      string `json:"ocr_text"`
}
```

### 2. 信息融合核心逻辑
- 从检索结果中提取 ImageInfo
- 与文本内容合并
- 为 LLM 提供增强上下文

### 3. 预留接口设计
- 只定义接口，不实现
- 配置文件驱动
- 便于后续对接

## 注意事项

1. **保留核心逻辑** - 保留 WeKnora 的图片输出核心算法
2. **剔除无关功能** - 只保留图片问答相关
3. **配置化依赖** - 所有外部依赖通过配置文件管理
4. **清晰注释** - 配置文件和接口都要有详细注释
