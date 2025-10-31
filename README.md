# RewardModel - 共享数据模型库

这是一个独立的 Go 模块，提供统一的 protobuf 数据模型和 MongoDB 操作接口。

## 特性

- 🎯 **统一模型**: 所有业务相关的 protobuf 模型都在这里定义
- 🔧 **通用接口**: 提供统一的 MongoDB 操作接口
- 📦 **Go Modules**: 作为独立模块，可以被其他项目依赖
- 🚀 **类型安全**: 使用 Go 泛型提供类型安全的操作
- 🛠️ **易于扩展**: 可以轻松添加新的模型和操作

## 安装

```bash
go get github.com/rewardmodel/models@latest
```

## 使用方法

### 1. 导入模块

```go
import (
    "github.com/rewardmodel/models/models"
    "github.com/rewardmodel/models/shared"
)
```

### 2. 创建模型实例

```go
import (
    "github.com/zeromicro/go-zero/core/stores/cache"
)

// 创建悬赏任务模型
bountyTaskModel := shared.NewBaseModelInterface[models.BountyTaskData](
    mongoURL, 
    database, 
    "bounty_tasks", 
    cacheConf,
)
```

### 3. 基本操作

```go
// 插入数据
task := &models.BountyTaskData{
    TaskId: 12345,
    BountyTitle: "测试任务",
    // ... 其他字段
}
err := bountyTaskModel.Insert(ctx, task)

// 查找数据
task, err := bountyTaskModel.FindOne(ctx, "task_id")

// 更新数据
err := bountyTaskModel.Update(ctx, "task_id", task)

// 删除数据
err := bountyTaskModel.Delete(ctx, "task_id")
```

### 4. 自定义模型

```go
type BountyTaskModel struct {
    *shared.BaseModelInterface[models.BountyTaskData]
}

func NewBountyTaskModel(url, db, collection string, c cache.CacheConf) *BountyTaskModel {
    baseInterface := shared.NewBaseModelInterface[models.BountyTaskData](url, db, collection, c)
    return &BountyTaskModel{BaseModelInterface: baseInterface}
}

// 添加自定义方法
func (m *BountyTaskModel) FindByStatus(ctx context.Context, status models.BountyTaskStatus) ([]*models.BountyTaskData, error) {
    filter := map[string]interface{}{
        "status": status,
    }
    return m.FindMany(ctx, filter)
}
```

## 项目结构

```
shared-proto/
├── go.mod                    # Go 模块定义
├── README.md                 # 说明文档
├── shared/                   # 共享组件
│   ├── model_base.go        # 基础模型
│   └── model_interface.go   # 通用接口
├── models/                   # 数据模型
│   └── v1/
│       └── bounty_task.proto # 悬赏任务模型
└── examples/                 # 使用示例
    └── bounty_task_model.go  # 悬赏任务模型示例
```

## 支持的模型

- `BountyTaskData` - 悬赏任务
- `BountyBillData` - 悬赏账单
- `UserData` - 用户信息
- `BrowseHistoryData` - 浏览历史
- 更多模型...

## 开发指南

### 添加新模型

1. 在 `models/v1/` 目录下添加新的 `.proto` 文件
2. 使用统一的 `package models` 和 `option go_package = "models"`
3. 运行 `go generate` 生成 Go 代码
4. 在 `examples/` 目录下添加使用示例

### 更新依赖

```bash
go mod tidy
```

## 许可证

MIT License