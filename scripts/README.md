# Shared-Proto 脚本工具

## fix_goctl_model.sh - Goctl 模型生成和修复脚本

### 概述

`fix_goctl_model.sh` 是一个自动化脚本，用于生成 MongoDB 模型并修复 goctl 生成代码中的常见问题。该脚本简化了从 proto 定义到可用 Go 模型的完整流程。

### 功能特性

- 🚀 **一键生成**：自动执行 goctl 模型生成
- 🧹 **自动清理**：删除不需要的 `*type*.go` 文件
- 🔧 **字段修复**：自动修复 `CreateAt/UpdateAt` 字段名
- 📦 **导入替换**：使用自定义导入块替换默认导入
- ⚡ **方法优化**：重写 CRUD 方法以支持缓存和自动时间戳
- 🎨 **代码格式化**：自动运行 `gofmt` 格式化代码

### 使用方法

#### 基本用法

```bash
./scripts/fix_goctl_model.sh <MODEL_NAME> <TARGET_DIR>
```

#### 参数说明

- `MODEL_NAME`：要生成的模型名称（如 `ProjectNameReview`）
- `TARGET_DIR`：目标目录路径（如 `./models/projectname_review_model`）
- `IMPORT_BLOCK_FILE`：可选的导入块文件路径

#### 使用示例

```bash
# 基本用法
./scripts/fix_goctl_model.sh ProjectNameReview ./models/projectname_review_model

# 使用自定义导入块
./scripts/fix_goctl_model.sh ProjectNameReview ./models/projectname_review_model ./scripts/custom_imports.txt

# 生成多个模型
./scripts/fix_goctl_model.sh ProjectNameReviewHistory ./models/projectname_review_history_model
./scripts/fix_goctl_model.sh ProjectNameReviewStats ./models/projectname_review_stats_model
```

### 脚本执行流程

1. **生成模型**：使用 `goctl model mongo` 生成基础模型代码
2. **清理文件**：删除包含 `type` 的文件名
3. **字段修复**：将 `CreateAt/UpdateAt` 修正为 `CreatedAt/UpdatedAt`
4. **导入替换**：使用自定义导入块（如果提供）
5. **方法重写**：重写 CRUD 方法以支持缓存和自动时间戳
6. **代码格式化**：运行 `gofmt` 格式化代码

### 生成的方法

脚本会重写以下方法：

#### Insert 方法
```go
func (m *defaultProjectNameReviewModel) Insert(ctx context.Context, data *ProjectNameReview) error {
    if data.Id == "" {
        data.Id = primitive.NewObjectID().Hex()
    }
    if data.CreatedAt == 0 {
        data.CreatedAt = time.Now().Unix()
    }
    if data.UpdatedAt == 0 {
        data.UpdatedAt = time.Now().Unix()
    }
    
    key := prefixProjectNameReviewCacheKey + data.Id
    _, err := m.conn.InsertOne(ctx, key, data)
    return err
}
```

#### FindOne 方法
```go
func (m *defaultProjectNameReviewModel) FindOne(ctx context.Context, id string) (*ProjectNameReview, error) {
    var data ProjectNameReview
    key := prefixProjectNameReviewCacheKey + id
    err := m.conn.FindOne(ctx, key, &data, bson.M{"_id": id})
    switch err {
    case nil:
        return &data, nil
    case monc.ErrNotFound:
        return nil, ErrNotFound
    default:
        return nil, err
    }
}
```

#### Update 方法
```go
func (m *defaultProjectNameReviewModel) Update(ctx context.Context, data *ProjectNameReview) error {
    data.UpdatedAt = time.Now().Unix()
    key := prefixProjectNameReviewCacheKey + data.Id
    res, err := m.conn.UpdateOne(ctx, key, bson.M{"_id": data.Id}, bson.M{"$set": data})
    return res, err
}
```

#### Delete 方法
```go
func (m *defaultProjectNameReviewModel) Delete(ctx context.Context, id string) error {
    key := prefixProjectNameReviewCacheKey + id
    res, err := m.conn.DeleteOne(ctx, key, bson.M{"_id": id})
    return res, err
}
```

### 导入块文件

脚本支持使用自定义导入块文件。如果没有提供，会尝试使用默认的 `./scripts/import_block.txt`。

#### 默认导入块示例

```go
"context"
"time"

"go.mongodb.org/mongo-driver/v2/bson"
"go.mongodb.org/mongo-driver/v2/mongo/options"
"github.com/zeromicro/go-zero/core/stores/mon"
"github.com/zeromicro/go-zero/core/stores/monc"
```

### 缓存键命名

脚本会自动生成缓存键前缀：
- 模型名：`ProjectNameReview` → 缓存键：`prefixProjectNameReviewCacheKey`
- 模型名：`MerchantViolationData` → 缓存键：`prefixMerchantViolationDataCacheKey`

### 错误处理

脚本包含完整的错误处理：
- 检查必需参数
- 验证目标目录存在
- 确保生成的文件存在
- 处理文件操作错误

### 依赖要求

- `goctl`：用于生成模型代码
- `gofmt`：用于代码格式化
- `awk`：用于文本处理
- `sed`：用于文本替换

### 注意事项

1. **文件权限**：确保脚本有执行权限
2. **目录结构**：目标目录必须存在
3. **Proto 文件**：确保对应的 proto 文件已正确定义
4. **导入块**：自定义导入块文件必须存在且格式正确

### 故障排除

#### 常见问题

1. **找不到 *modelgen.go 文件**
   ```bash
   # 检查目标目录
   ls -la ./models/projectname_review_model/
   ```

2. **导入块替换失败**
   ```bash
   # 检查导入块文件格式
   cat ./scripts/import_block.txt
   ```

3. **权限问题**
   ```bash
   # 添加执行权限
   chmod +x ./scripts/fix_goctl_model.sh
   ```

### 示例：完整工作流

```bash
# 1. 确保脚本有执行权限
chmod +x ./scripts/fix_goctl_model.sh

# 2. 生成项目名称审核模型
./scripts/fix_goctl_model.sh ProjectNameReview ./models/projectname_review_model

# 3. 生成审核历史模型
./scripts/fix_goctl_model.sh ProjectNameReviewHistory ./models/projectname_review_history_model

# 4. 生成审核统计模型
./scripts/fix_goctl_model.sh ProjectNameReviewStats ./models/projectname_review_stats_model

# 5. 验证生成的文件
ls -la ./models/projectname_review_model/
```

### 贡献

如需改进脚本功能，请：
1. 修改脚本文件
2. 更新此 README 文档
3. 测试新功能
4. 提交 Pull Request

---

**注意**：此脚本专为 shared-proto 项目设计，使用前请确保了解项目结构和依赖关系。
