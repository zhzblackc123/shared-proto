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

var prefixUserTaskCacheKey = "cache:userTask:"

type userTaskModel interface {
	Insert(ctx context.Context, data *UserTask) error
	FindOne(ctx context.Context, id string) (*UserTask, error)
	Update(ctx context.Context, data *UserTask) (*mongo.UpdateResult, error)
	Delete(ctx context.Context, id string) (int64, error)
	CreateIndexes(ctx context.Context) error
}

type defaultUserTaskModel struct {
	conn *monc.Model
}

func newDefaultUserTaskModel(conn *monc.Model) *defaultUserTaskModel {
	return &defaultUserTaskModel{conn: conn}
}

func (m *defaultUserTaskModel) Insert(ctx context.Context, data *UserTask) error {

	if data.Id == "" {
		data.Id = primitive.NewObjectID().Hex()
	}

	key := prefixUserTaskCacheKey + data.Id
	_, err := m.conn.InsertOne(ctx, key, data)
	return err
}

func (m *defaultUserTaskModel) FindOne(ctx context.Context, id string) (*UserTask, error) {

	var data UserTask
	key := prefixUserTaskCacheKey + id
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

func (m *defaultUserTaskModel) Update(ctx context.Context, data *UserTask) (*mongo.UpdateResult, error) {
	key := prefixUserTaskCacheKey + data.Id
	res, err := m.conn.UpdateOne(ctx, key, bson.M{"_id": data.Id}, bson.M{"$set": data})
	return res, err
}

func (m *defaultUserTaskModel) Delete(ctx context.Context, id string) (int64, error) {
	key := prefixUserTaskCacheKey + id
	res, err := m.conn.DeleteOne(ctx, key, bson.M{"_id": id})
	return res, err
}

// CreateIndexes 为 user_task 集合创建常用索引
func (m *defaultUserTaskModel) CreateIndexes(ctx context.Context) error {
	// 定义要创建的索引
	requiredIndexes := map[string]mongo.IndexModel{
		"idx_user_id":       {Keys: bson.D{{Key: "userId", Value: 1}}, Options: options.Index().SetName("idx_user_id")},
		"idx_user_com_time": {Keys: bson.D{{Key: "userId", Value: 1}, {Key: "comTime", Value: -1}}, Options: options.Index().SetName("idx_user_com_time")},
		"idx_pid":           {Keys: bson.D{{Key: "pid", Value: 1}}, Options: options.Index().SetName("idx_pid")},
		"idx_appid":         {Keys: bson.D{{Key: "appid", Value: 1}}, Options: options.Index().SetName("idx_appid")},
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
					if name != "_id_" && name != "idx_user_id" && name != "idx_user_com_time" && name != "idx_pid" && name != "idx_appid" {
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
