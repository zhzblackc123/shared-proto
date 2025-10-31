#!/bin/bash

# 更新所有 proto 文件的 go_package 选项
echo "🔄 更新 proto 文件的 go_package 选项..."

for proto_file in proto/*.proto; do
    if [ -f "$proto_file" ]; then
        echo "处理文件: $proto_file"
        
        # 备份原文件
        cp "$proto_file" "$proto_file.bak"
        
        # 更新 go_package 选项
        sed -i '' 's|option go_package = "BangBangKe/api/models";|option go_package = "rewardmodel/models/models";|g' "$proto_file"
        
        # 检查是否有其他 go_package 格式需要更新
        sed -i '' 's|option go_package = "models";|option go_package = "rewardmodel/models/models";|g' "$proto_file"
        
        echo "✅ 已更新: $proto_file"
    fi
done

echo "🎉 所有 proto 文件已更新完成！"
