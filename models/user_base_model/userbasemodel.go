package model

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/monc"
	redisConf "github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zhzblackc123/shared-proto/models/utils"
)

var _ UserBaseModel = (*customUserBaseModel)(nil)

type (
	// UserBaseModel is an interface to be customized, add more methods here,
	// and implement the added methods in customUserBaseModel.
	UserBaseModel interface {
		userBaseModel
	}

	customUserBaseModel struct {
		*defaultUserBaseModel
	}
)

// DefaultUserBaseCollection 统一的集合名，确保各处一致
const DefaultUserBaseCollection = "user_base"

// NewUserBaseModel returns a model for the mongo.
func NewUserBaseModel(url, db, collection string, c cache.CacheConf) UserBaseModel {
	conn := monc.MustNewModel(url, db, collection, c)
	m := &customUserBaseModel{
		defaultUserBaseModel: newDefaultUserBaseModel(conn),
	}
	// 启动时创建常用索引（忽略错误）
	_ = m.CreateIndexes(context.Background())
	return m
}

// NewUserBaseModelFromConfig 从配置创建用户基础数据模型
// mongoURI 应该已经包含数据库信息，如 mongodb://localhost:27017/bigwin
func NewUserBaseModelFromConfig(mongoURI, redisAddr string) UserBaseModel {
	// 创建缓存配置
	cacheConf := cache.CacheConf{
		{
			RedisConf: redisConf.RedisConf{
				Host: redisAddr,
				Type: "node",
			},
			Weight: 100,
		},
	}

	// 确保mongoURI有正确的scheme
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017/bigwin"
	} else if !strings.HasPrefix(mongoURI, "mongodb://") && !strings.HasPrefix(mongoURI, "mongodb+srv://") {
		// 如果没有scheme，添加默认的mongodb://
		mongoURI = "mongodb://" + mongoURI
	}

	// 从mongoURI中提取数据库名
	dbName := utils.ExtractDatabaseFromURI(mongoURI)
	if dbName == "" {
		dbName = "bigwin" // 默认数据库名
	}

	// 构建不包含数据库名的连接字符串
	baseURI := utils.RemoveDatabaseFromURI(mongoURI)

	// 创建模型实例，使用统一的集合名
	return NewUserBaseModel(
		baseURI,                   // 不包含数据库名的连接字符串
		dbName,                    // 从URI中提取的数据库名
		DefaultUserBaseCollection, // 使用统一的集合名
		cacheConf,                 // 缓存配置
	)
}
