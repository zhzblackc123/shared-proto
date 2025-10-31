.PHONY: generate clean models build

# 生成模型代码（包含 proto 生成和 bson 标签注入）
models:
	@echo "🔧 生成 protobuf 代码..."
	@buf generate
	@echo "🏷️  注入 bson 标签..."
	@protoc-go-inject-tag -input="./gen/go/*.pb.go"
	@echo "✅ 模型代码生成完成"

# 编译模型代码
build:
	@echo "🔨 编译模型代码..."
	@cd models && go build
	@echo "✅ 编译完成"

# 清理生成的文件
clean:
	@echo "🧹 清理生成的文件..."
	@rm -rf models/proto/
	@rm -rf gen/
	@echo "✅ 清理完成"

# 重新生成
regenerate: clean generate
	@echo "🔄 重新生成完成"
