// goctl 1.7.3

package model

import (
	"context"

	. "github.com/zhzblackc123/shared-proto/gen/go"

	"github.com/zeromicro/go-zero/core/stores/monc"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var prefixUserBaseCacheKey = "cache:userBase:"

type userBaseModel interface {
	Insert(ctx context.Context, data *UserBase) error
	FindOne(ctx context.Context, id string) (*UserBase, error)
	Update(ctx context.Context, data *UserBase) (*mongo.UpdateResult, error)
	Delete(ctx context.Context, id string) (int64, error)
	CreateIndexes(ctx context.Context) error
}

type defaultUserBaseModel struct {
	conn *monc.Model
}

func newDefaultUserBaseModel(conn *monc.Model) *defaultUserBaseModel {
	return &defaultUserBaseModel{conn: conn}
}

func (m *defaultUserBaseModel) Insert(ctx context.Context, data *UserBase) error {

	if data.Id == "" {
		data.Id = primitive.NewObjectID().Hex()
	}

	key := prefixUserBaseCacheKey + data.Id
	_, err := m.conn.InsertOne(ctx, key, data)
	return err
}

func (m *defaultUserBaseModel) FindOne(ctx context.Context, id string) (*UserBase, error) {

	var data UserBase
	key := prefixUserBaseCacheKey + id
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

func (m *defaultUserBaseModel) Update(ctx context.Context, data *UserBase) (*mongo.UpdateResult, error) {
	key := prefixUserBaseCacheKey + data.Id
	res, err := m.conn.UpdateOne(ctx, key, bson.M{"_id": data.Id}, bson.M{"$set": data})
	return res, err
}

func (m *defaultUserBaseModel) Delete(ctx context.Context, id string) (int64, error) {
	key := prefixUserBaseCacheKey + id
	res, err := m.conn.DeleteOne(ctx, key, bson.M{"_id": id})
	return res, err
}

// CreateIndexes 为 user_base 集合创建常用索引
func (m *defaultUserBaseModel) CreateIndexes(ctx context.Context) error {
	// 定义要创建的索引
	requiredIndexes := map[string]mongo.IndexModel{
		"idx_user_id": {Keys: bson.D{{Key: "userId", Value: 1}}, Options: options.Index().SetName("idx_user_id").SetUnique(true)},
	}

	// 1. 获取现有索引，只删除不需要的索引
	existing := map[string]struct{}{}
	cur, err := m.conn.Indexes().List(ctx)
	if err == nil {
		defer cur.Close(ctx)
		for cur.Next(ctx) {
			var doc bson.M
			if err := cur.Decode(&doc); err == nil {
				if name, ok := doc["name"].(string); ok {
					existing[name] = struct{}{}
					// 删除不需要的索引（除了默认的_id索引和我们要创建的索引）
					if name != "_id_" && name != "idx_user_id" {
						_ = m.conn.Indexes().DropOne(ctx, name)
					}
				}
			}
		}
	}

	// 2. 收集不存在的索引，一次性创建
	var missingIndexes []mongo.IndexModel
	for name, indexModel := range requiredIndexes {
		if _, exists := existing[name]; !exists {
			missingIndexes = append(missingIndexes, indexModel)
		}
	}

	// 一次性创建所有缺失的索引
	if len(missingIndexes) > 0 {
		_, _ = m.conn.Indexes().CreateMany(ctx, missingIndexes)
	}

	return nil
}
