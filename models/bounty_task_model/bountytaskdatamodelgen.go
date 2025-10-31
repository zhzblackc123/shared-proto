// goctl 1.7.3

package model

import (
	"context"
	"fmt"
	"strconv"
	"time"

	. "github.com/zhzblackc123/shared-proto/gen/go"

	"github.com/cespare/xxhash/v2"
	"github.com/zeromicro/go-zero/core/stores/monc"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// 注意：变更数据模型字段类型后请提升版本以避开旧缓存
var prefixBountyTaskDataCacheKey = "cache:v16:bountyTaskData:"

type bountyTaskDataModel interface {
	Insert(ctx context.Context, data *BountyTaskData) error
	FindOne(ctx context.Context, id string) (*BountyTaskData, error)
	Update(ctx context.Context, data *BountyTaskData) (*mongo.UpdateResult, error)
	Delete(ctx context.Context, id string) (int64, error)
	DeleteWithData(ctx context.Context, task *BountyTaskData) (int64, error)
	// 扩展方法
	FindByCreator(ctx context.Context, creatorUserId int64, page, pageSize int32) ([]*BountyTaskData, int64, error)
	FindByStatus(ctx context.Context, status BountyTaskStatus, page, pageSize int32) ([]*BountyTaskData, int64, error)
	FindByStatuses(ctx context.Context, statuses []BountyTaskStatus, page, pageSize int32) ([]*BountyTaskData, int64, error)
	FindByCreatorAndStatuses(ctx context.Context, creatorUserId int64, statuses []BountyTaskStatus, page, pageSize int32) ([]*BountyTaskData, int64, error)
	FindHotTasks(ctx context.Context, limit int32) ([]*BountyTaskData, error)
	FindByTaskId(ctx context.Context, taskId int64) (*BountyTaskData, error)
	UpdateFields(ctx context.Context, id string, fields bson.M) (*mongo.UpdateResult, error)
	UpdateWithOperators(ctx context.Context, id string, update interface{}) (*mongo.UpdateResult, error)
	UpdateWithOperatorsByTaskId(ctx context.Context, taskId int64, update interface{}) (*mongo.UpdateResult, error)
	UpdateWithOperatorsByTaskIdWithData(ctx context.Context, task *BountyTaskData, update interface{}) (*mongo.UpdateResult, error)
	CreateIndexes(ctx context.Context) error
	// 统计：按创建者+时间范围
	CountByCreatorInRange(ctx context.Context, creatorUserId int64, start, end int64) (int64, error)
	// 统计：按创建者累计数量
	CountByCreator(ctx context.Context, creatorUserId int64) (int64, error)
	// 清理：按状态+时间范围删除
	DeleteByStatusBefore(ctx context.Context, status BountyTaskStatus, beforeTs int64) (int64, error)
	DeleteByStatusesBefore(ctx context.Context, statuses []BountyTaskStatus, beforeTs int64) (int64, error)

	// 置顶相关方法
	PinTask(ctx context.Context, taskId int64, duration int64) error                             // 置顶任务（duration为0表示永久置顶）
	UnpinTask(ctx context.Context, taskId int64) error                                           // 取消置顶
	FindPinnedTasks(ctx context.Context, page, pageSize int32) ([]*BountyTaskData, int64, error) // 查询置顶任务
	FindExpiredPinnedTasks(ctx context.Context) ([]*BountyTaskData, error)                       // 查询过期置顶任务
	CleanExpiredPinnedTasks(ctx context.Context) (int64, error)                                  // 清理过期置顶任务

	// 公共任务查询（排除指定创建者）
	FindPublicTasksExcludingCreators(ctx context.Context, status BountyTaskStatus, excludedCreatorIDs []int64, page, pageSize int32) ([]*BountyTaskData, int64, error)

	// 管理统计：初始化与原子自增（浏览等）
	InitManageStatsIfAbsentByTaskId(ctx context.Context, taskId int64) error
	AddViewByTaskId(ctx context.Context, taskId int64, delta int64) (*mongo.UpdateResult, error)

	// admin
	List(ctx context.Context, page, pageSize int32, filters map[string]interface{}) ([]*BountyTaskData, int32, error)
}

type defaultBountyTaskDataModel struct {
	conn *monc.Model
}

func newDefaultBountyTaskDataModel(conn *monc.Model) *defaultBountyTaskDataModel {
	return &defaultBountyTaskDataModel{conn: conn}
}

func (m *defaultBountyTaskDataModel) Insert(ctx context.Context, data *BountyTaskData) error {
	if data.Id == "" {
		data.Id = primitive.NewObjectID().Hex()
	}

	if data.TaskId == 0 {
		data.TaskId = int64(xxhash.Sum64String(data.Id))
	}

	if data.CreatedAt == 0 {
		data.CreatedAt = time.Now().Unix()
	}
	if data.UpdatedAt == 0 {
		data.UpdatedAt = time.Now().Unix()
	}

	key := prefixBountyTaskDataCacheKey + data.Id
	_, err := m.conn.InsertOne(ctx, key, data)
	if err == nil {
		// 清除相关缓存
		m.clearRelatedCaches(ctx, data)
	}
	return err
}

func (m *defaultBountyTaskDataModel) FindOne(ctx context.Context, id string) (*BountyTaskData, error) {

	var data BountyTaskData
	key := prefixBountyTaskDataCacheKey + id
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

func (m *defaultBountyTaskDataModel) Update(ctx context.Context, data *BountyTaskData) (*mongo.UpdateResult, error) {
	data.UpdatedAt = time.Now().Unix()
	key := prefixBountyTaskDataCacheKey + data.Id
	res, err := m.conn.UpdateOne(ctx, key, bson.M{"_id": data.Id}, bson.M{"$set": data})
	if err == nil {
		// 清除所有任务相关的缓存（因为更新任务会影响列表查询）
		m.clearAllCaches(ctx)
	}
	return res, err
}

func (m *defaultBountyTaskDataModel) Delete(ctx context.Context, id string) (int64, error) {
	key := prefixBountyTaskDataCacheKey + id
	res, err := m.conn.DeleteOne(ctx, key, bson.M{"_id": id})
	if err == nil {
		// 清除所有任务相关的缓存（因为删除任务会影响列表查询）
		m.clearAllCaches(ctx)
	}
	return res, err
}

func (m *defaultBountyTaskDataModel) DeleteWithData(ctx context.Context, task *BountyTaskData) (int64, error) {
	key := prefixBountyTaskDataCacheKey + task.Id
	res, err := m.conn.DeleteOne(ctx, key, bson.M{"_id": task.Id})
	if err == nil {
		// 清除所有任务相关的缓存（因为删除任务会影响列表查询）
		m.clearAllCaches(ctx)
	}
	return res, err
}

// FindByCreator 根据创建者查询任务
func (m *defaultBountyTaskDataModel) FindByCreator(ctx context.Context, creatorUserId int64, page, pageSize int32) ([]*BountyTaskData, int64, error) {
	filter := bson.M{"creator_user_id": creatorUserId}
	skip := (page - 1) * pageSize

	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	// 使用缓存键
	key := prefixBountyTaskDataCacheKey + "creator:" + fmt.Sprintf("%d", creatorUserId) + ":page:" + strconv.Itoa(int(page)) + ":size:" + strconv.Itoa(int(pageSize))

	var tasks []*BountyTaskData
	var total int64

	// 查询任务列表 - 先尝试从缓存获取
	err := m.conn.GetCache(key, &tasks)
	if err != nil || tasks == nil {
		// 缓存未命中，从数据库查询
		err = m.conn.Find(ctx, &tasks, filter, opts)
		if err != nil {
			return nil, 0, err
		}
		// 将结果存入缓存
		m.conn.SetCache(key, tasks)
	}

	// 统计总数
	total, err = m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// FindByStatus 根据状态查询任务
func (m *defaultBountyTaskDataModel) FindByStatus(ctx context.Context, status BountyTaskStatus, page, pageSize int32) ([]*BountyTaskData, int64, error) {
	filter := bson.M{"status": int32(status)}
	skip := (page - 1) * pageSize

	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	// 使用缓存键
	key := prefixBountyTaskDataCacheKey + "status:" + strconv.Itoa(int(status)) + ":page:" + strconv.Itoa(int(page)) + ":size:" + strconv.Itoa(int(pageSize))

	var tasks []*BountyTaskData
	var total int64

	// 查询任务列表 - 先尝试从缓存获取
	err := m.conn.GetCache(key, &tasks)
	if err != nil || tasks == nil {
		// 缓存未命中，从数据库查询
		err = m.conn.Find(ctx, &tasks, filter, opts)
		if err != nil {
			return nil, 0, err
		}
		// 将结果存入缓存
		m.conn.SetCache(key, tasks)
	}

	// 统计总数
	total, err = m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// FindByStatuses 根据多个状态查询任务（默认用于推荐：APPROVED 与 ACTIVE）
func (m *defaultBountyTaskDataModel) FindByStatuses(ctx context.Context, statuses []BountyTaskStatus, page, pageSize int32) ([]*BountyTaskData, int64, error) {
	if len(statuses) == 0 {
		return []*BountyTaskData{}, 0, nil
	}
	inVals := make([]int32, 0, len(statuses))
	for _, s := range statuses {
		inVals = append(inVals, int32(s))
	}
	filter := bson.M{"status": bson.M{"$in": inVals}}
	skip := (page - 1) * pageSize

	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	var tasks []*BountyTaskData
	if err := m.conn.Find(ctx, &tasks, filter, opts); err != nil {
		return nil, 0, err
	}
	total, err := m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

// FindByCreatorAndStatuses 根据创建者和多个状态查询任务
func (m *defaultBountyTaskDataModel) FindByCreatorAndStatuses(ctx context.Context, creatorUserId int64, statuses []BountyTaskStatus, page, pageSize int32) ([]*BountyTaskData, int64, error) {
	if len(statuses) == 0 {
		return []*BountyTaskData{}, 0, nil
	}
	inVals := make([]int32, 0, len(statuses))
	for _, s := range statuses {
		inVals = append(inVals, int32(s))
	}
	filter := bson.M{
		"creator_user_id": creatorUserId,
		"status":          bson.M{"$in": inVals},
	}
	skip := (page - 1) * pageSize

	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	// 使用缓存键
	key := prefixBountyTaskDataCacheKey + "creator:" + fmt.Sprintf("%d", creatorUserId) + ":statuses:" + fmt.Sprintf("%v", inVals) + ":page:" + strconv.Itoa(int(page)) + ":size:" + strconv.Itoa(int(pageSize))

	// 调试信息
	fmt.Printf("🔍 [FindByCreatorAndStatuses] creatorUserId: %d, statuses: %v, inVals: %v, filter: %+v\n", creatorUserId, statuses, inVals, filter)

	var tasks []*BountyTaskData
	var total int64

	// 查询任务列表 - 先尝试从缓存获取
	err := m.conn.GetCache(key, &tasks)
	if err != nil || tasks == nil {
		// 缓存未命中，从数据库查询
		fmt.Printf("🔍 [FindByCreatorAndStatuses] 缓存未命中，从数据库查询\n")
		err = m.conn.Find(ctx, &tasks, filter, opts)
		if err != nil {
			return nil, 0, err
		}
		// 将结果存入缓存
		m.conn.SetCache(key, tasks)
		fmt.Printf("🔍 [FindByCreatorAndStatuses] 查询到 %d 个任务\n", len(tasks))
		if len(tasks) > 0 {
			fmt.Printf("🔍 [FindByCreatorAndStatuses] 第一个任务状态: %d\n", tasks[0].Status)
		}
	} else {
		fmt.Printf("🔍 [FindByCreatorAndStatuses] 从缓存获取到 %d 个任务\n", len(tasks))
	}

	// 统计总数
	total, err = m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// FindHotTasks 获取热门任务
func (m *defaultBountyTaskDataModel) FindHotTasks(ctx context.Context, limit int32) ([]*BountyTaskData, error) {
	filter := bson.M{"status": int32(BountyTaskStatus_BOUNTY_TASK_STATUS_ACTIVE)}

	opts := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.M{"current_participants": -1, "created_at": -1})

	// 使用缓存键
	key := prefixBountyTaskDataCacheKey + "hot:" + strconv.Itoa(int(limit))

	var tasks []*BountyTaskData

	// 查询热门任务 - 先尝试从缓存获取
	err := m.conn.GetCache(key, &tasks)
	if err != nil || tasks == nil {
		// 缓存未命中，从数据库查询
		err = m.conn.Find(ctx, &tasks, filter, opts)
		if err != nil {
			// 如果是没有找到文档的错误，返回空数组而不是错误
			if err == mongo.ErrNoDocuments {
				return []*BountyTaskData{}, nil
			}
			return nil, err
		}
		// 将结果存入缓存
		m.conn.SetCache(key, tasks)
	}

	// 确保返回的切片不为 nil
	if tasks == nil {
		tasks = []*BountyTaskData{}
	}

	return tasks, nil
}

// FindByTaskId 根据 task_id 查询任务
func (m *defaultBountyTaskDataModel) FindByTaskId(ctx context.Context, taskId int64) (*BountyTaskData, error) {
	filter := bson.M{"task_id": taskId}

	// 使用缓存键
	key := prefixBountyTaskDataCacheKey + "task_id:" + fmt.Sprintf("%d", taskId)

	var data BountyTaskData
	err := m.conn.FindOne(ctx, key, &data, filter)
	switch err {
	case nil:
		return &data, nil
	case monc.ErrNotFound:
		return nil, ErrNotFound
	default:
		return nil, err
	}
}

// UpdateFields 按 id 增量更新字段，并驱逐以 id 为键的缓存
func (m *defaultBountyTaskDataModel) UpdateFields(ctx context.Context, id string, fields bson.M) (*mongo.UpdateResult, error) {
	if fields == nil {
		fields = bson.M{}
	}
	// 维护更新时间
	if _, ok := fields["updated_at"]; !ok {
		fields["updated_at"] = time.Now().Unix()
	}
	key := prefixBountyTaskDataCacheKey + id
	res, err := m.conn.UpdateOne(ctx, key, bson.M{"_id": id}, bson.M{"$set": fields})
	if err == nil {
		// 清除所有任务相关的缓存（因为更新任务会影响列表查询）
		m.clearAllCaches(ctx)
	}
	return res, err
}

// UpdateWithOperators 支持 MongoDB 操作符的更新方法（如 $addToSet, $pull 等）
func (m *defaultBountyTaskDataModel) UpdateWithOperators(ctx context.Context, id string, update interface{}) (*mongo.UpdateResult, error) {
	var updateDoc bson.M

	// 类型转换处理
	switch v := update.(type) {
	case bson.M:
		updateDoc = v
	case primitive.M:
		updateDoc = bson.M(v)
	case map[string]interface{}:
		updateDoc = bson.M(v)
	default:
		return nil, fmt.Errorf("unsupported update type: %T", update)
	}

	if updateDoc == nil {
		updateDoc = bson.M{}
	}

	// 如果没有 updated_at，在 $set 中添加
	if setFields, ok := updateDoc["$set"]; ok {
		// 处理不同类型的 $set 字段
		var setMap bson.M
		switch v := setFields.(type) {
		case bson.M:
			setMap = v
		case primitive.M:
			setMap = bson.M(v)
		case map[string]interface{}:
			setMap = bson.M(v)
		default:
			setMap = bson.M{}
		}

		if _, hasUpdatedAt := setMap["updated_at"]; !hasUpdatedAt {
			setMap["updated_at"] = time.Now().Unix()
		}
		updateDoc["$set"] = setMap
	} else {
		// 如果没有 $set 操作，添加一个
		updateDoc["$set"] = bson.M{"updated_at": time.Now().Unix()}
	}

	key := prefixBountyTaskDataCacheKey + id
	res, err := m.conn.UpdateOne(ctx, key, bson.M{"_id": id}, updateDoc)
	if err == nil {
		// 清除所有任务相关的缓存（因为更新任务会影响列表查询）
		m.clearAllCaches(ctx)
	}
	return res, err
}

// UpdateWithOperatorsByTaskId 支持 MongoDB 操作符的更新方法（根据 taskId 更新）
func (m *defaultBountyTaskDataModel) UpdateWithOperatorsByTaskId(ctx context.Context, taskId int64, update interface{}) (*mongo.UpdateResult, error) {
	// 先获取任务数据，以便更新后清除精确的缓存
	task, err := m.FindByTaskId(ctx, taskId)
	if err != nil {
		return nil, fmt.Errorf("获取任务数据失败: %v", err)
	}

	var updateDoc bson.M

	// 类型转换处理
	switch v := update.(type) {
	case bson.M:
		updateDoc = v
	case primitive.M:
		updateDoc = bson.M(v)
	case map[string]interface{}:
		updateDoc = bson.M(v)
	default:
		return nil, fmt.Errorf("unsupported update type: %T", update)
	}

	if updateDoc == nil {
		updateDoc = bson.M{}
	}

	// 如果没有 updated_at，在 $set 中添加
	if setFields, ok := updateDoc["$set"]; ok {
		// 处理不同类型的 $set 字段
		var setMap bson.M
		switch v := setFields.(type) {
		case bson.M:
			setMap = v
		case primitive.M:
			setMap = bson.M(v)
		case map[string]interface{}:
			setMap = bson.M(v)
		default:
			setMap = bson.M{}
		}

		if _, hasUpdatedAt := setMap["updated_at"]; !hasUpdatedAt {
			setMap["updated_at"] = time.Now().Unix()
		}
		updateDoc["$set"] = setMap
	} else {
		// 如果没有 $set 操作，添加一个
		updateDoc["$set"] = bson.M{"updated_at": time.Now().Unix()}
	}

	// 使用 task_id 作为过滤条件进行更新
	filter := bson.M{"task_id": taskId}

	// 使用 UpdateOneNoCache 方法，直接操作 MongoDB 而不通过缓存
	res, err := m.conn.UpdateOneNoCache(ctx, filter, updateDoc)
	if err == nil {
		// 清除相关缓存，使用具体的任务数据
		m.clearRelatedCaches(ctx, task)
	}
	return res, err
}

// UpdateWithOperatorsByTaskIdWithData 支持 MongoDB 操作符的更新方法（根据 taskId 更新，使用已有数据）
func (m *defaultBountyTaskDataModel) UpdateWithOperatorsByTaskIdWithData(ctx context.Context, task *BountyTaskData, update interface{}) (*mongo.UpdateResult, error) {
	var updateDoc bson.M

	// 类型转换处理
	switch v := update.(type) {
	case bson.M:
		updateDoc = v
	case primitive.M:
		updateDoc = bson.M(v)
	case map[string]interface{}:
		updateDoc = bson.M(v)
	default:
		return nil, fmt.Errorf("unsupported update type: %T", update)
	}

	if updateDoc == nil {
		updateDoc = bson.M{}
	}

	// 如果没有 updated_at，在 $set 中添加
	if setFields, ok := updateDoc["$set"]; ok {
		// 处理不同类型的 $set 字段
		var setMap bson.M
		switch v := setFields.(type) {
		case bson.M:
			setMap = v
		case primitive.M:
			setMap = bson.M(v)
		case map[string]interface{}:
			setMap = bson.M(v)
		default:
			setMap = bson.M{}
		}

		if _, hasUpdatedAt := setMap["updated_at"]; !hasUpdatedAt {
			setMap["updated_at"] = time.Now().Unix()
		}
		updateDoc["$set"] = setMap
	} else {
		// 如果没有 $set 操作，添加一个
		updateDoc["$set"] = bson.M{"updated_at": time.Now().Unix()}
	}

	// 若本次是对 participant_user_ids 执行 $addToSet，先确保该字段已初始化为数组，避免对 null 执行集合操作
	if addSetRaw, ok := updateDoc["$addToSet"]; ok {
		var addSet bson.M
		switch v := addSetRaw.(type) {
		case bson.M:
			addSet = v
		case primitive.M:
			addSet = bson.M(v)
		case map[string]interface{}:
			addSet = bson.M(v)
		}
		if addSet != nil {
			if _, has := addSet["participant_user_ids"]; has {
				// 仅当字段不存在或为 null 时初始化为空数组
				_, _ = m.conn.UpdateOneNoCache(ctx,
					bson.M{
						"task_id": task.TaskId,
						"$or":     []bson.M{{"participant_user_ids": bson.M{"$exists": false}}, {"participant_user_ids": nil}},
					},
					bson.M{"$set": bson.M{"participant_user_ids": []int64{}}},
				)
			}
		}
	}

	// 使用 task_id 作为过滤条件进行更新
	filter := bson.M{"task_id": task.TaskId}

	// 使用 UpdateOneNoCache 方法，直接操作 MongoDB 而不通过缓存
	res, err := m.conn.UpdateOneNoCache(ctx, filter, updateDoc)
	if err == nil {
		// 清除相关缓存，使用传入的任务数据
		m.clearRelatedCaches(ctx, task)
	}
	return res, err
}

// CreateIndexes 为 bounty_tasks 集合创建常用索引
// 只删除不需要的索引，保留要创建的索引，提高效率
func (m *defaultBountyTaskDataModel) CreateIndexes(ctx context.Context) error {
	// 定义要创建的索引
	requiredIndexes := map[string]mongo.IndexModel{
		"idx_task_id":            {Keys: bson.D{{Key: "task_id", Value: 1}}, Options: options.Index().SetName("idx_task_id").SetUnique(true)},
		"idx_creator_status":     {Keys: bson.D{{Key: "creator_user_id", Value: 1}, {Key: "status", Value: 1}}, Options: options.Index().SetName("idx_creator_status")},
		"idx_status_created":     {Keys: bson.D{{Key: "status", Value: 1}, {Key: "created_at", Value: -1}}, Options: options.Index().SetName("idx_status_created")},
		"idx_device_status":      {Keys: bson.D{{Key: "device_type", Value: 1}, {Key: "status", Value: 1}}, Options: options.Index().SetName("idx_device_status")},
		"idx_price_status":       {Keys: bson.D{{Key: "unit_price", Value: 1}, {Key: "status", Value: 1}}, Options: options.Index().SetName("idx_price_status")},
		"idx_deadline_status":    {Keys: bson.D{{Key: "deadline_at", Value: 1}, {Key: "status", Value: 1}}, Options: options.Index().SetName("idx_deadline_status")},
		"idx_participants":       {Keys: bson.D{{Key: "current_participants", Value: -1}}, Options: options.Index().SetName("idx_participants")},
		"idx_creator_created_at": {Keys: bson.D{{Key: "creator_user_id", Value: 1}, {Key: "created_at", Value: -1}}, Options: options.Index().SetName("idx_creator_created_at")},
		"idx_status_completed":   {Keys: bson.D{{Key: "status", Value: 1}, {Key: "completed_at", Value: 1}}, Options: options.Index().SetName("idx_status_completed")},
		"idx_status_updated":     {Keys: bson.D{{Key: "status", Value: 1}, {Key: "updated_at", Value: 1}}, Options: options.Index().SetName("idx_status_updated")},
		"idx_pinned_created":     {Keys: bson.D{{Key: "pinned_at", Value: -1}, {Key: "created_at", Value: -1}}, Options: options.Index().SetName("idx_pinned_created")},
		"idx_pinned_until":       {Keys: bson.D{{Key: "pinned_until", Value: 1}}, Options: options.Index().SetName("idx_pinned_until")},
		"idx_pinned_expiry":      {Keys: bson.D{{Key: "pinned_at", Value: 1}, {Key: "pinned_until", Value: 1}}, Options: options.Index().SetName("idx_pinned_expiry")},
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
					if name != "_id_" && name != "idx_task_id" && name != "idx_creator_status" && name != "idx_status_created" &&
						name != "idx_device_status" && name != "idx_price_status" && name != "idx_deadline_status" &&
						name != "idx_participants" && name != "idx_creator_created_at" && name != "idx_status_completed" &&
						name != "idx_status_updated" && name != "idx_pinned_created" && name != "idx_pinned_until" &&
						name != "idx_pinned_expiry" {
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

// clearRelatedCaches 清除相关的缓存键
func (m *defaultBountyTaskDataModel) clearRelatedCaches(ctx context.Context, task *BountyTaskData) {
	// 清除所有相关的缓存键
	keys := []string{
		// 清除具体任务的缓存（通过 ObjectId）
		prefixBountyTaskDataCacheKey + task.Id,
		// 清除通过 task_id 查询的缓存
		prefixBountyTaskDataCacheKey + "task_id:" + fmt.Sprintf("%d", task.TaskId),
		// 清除创建者相关的缓存
		prefixBountyTaskDataCacheKey + "creator:" + fmt.Sprintf("%d", task.CreatorUserId) + ":*",
		// 清除状态相关的缓存
		prefixBountyTaskDataCacheKey + "status:" + strconv.Itoa(int(task.Status)) + ":*",
		// 清除热门任务缓存
		prefixBountyTaskDataCacheKey + "hot:*",
		// 清除置顶任务缓存
		prefixBountyTaskDataCacheKey + "pinned:*",
	}

	// 使用通配符删除相关缓存，DelCache 支持多个 key
	m.conn.DelCache(ctx, keys...)

	// 额外清除所有版本的缓存键（防止版本升级后的缓存残留）
	oldVersionPatterns := []string{
		"cache:v7:bountyTaskData:" + task.Id,
		"cache:v7:bountyTaskData:" + "task_id:" + fmt.Sprintf("%d", task.TaskId),
		"cache:v6:bountyTaskData:" + task.Id,
		"cache:v6:bountyTaskData:" + "task_id:" + fmt.Sprintf("%d", task.TaskId),
		"cache:v5:bountyTaskData:" + task.Id,
		"cache:v5:bountyTaskData:" + "task_id:" + fmt.Sprintf("%d", task.TaskId),
	}
	m.conn.DelCache(ctx, oldVersionPatterns...)
}

// clearAllCaches 清除所有任务相关的缓存
func (m *defaultBountyTaskDataModel) clearAllCaches(ctx context.Context) {
	// 清除所有任务相关的缓存键
	patterns := []string{
		prefixBountyTaskDataCacheKey + "creator:*",
		prefixBountyTaskDataCacheKey + "status:*",
		prefixBountyTaskDataCacheKey + "task_id:*",
		prefixBountyTaskDataCacheKey + "hot:*",
		prefixBountyTaskDataCacheKey + "pinned:*",
	}

	// 使用通配符删除所有相关缓存，DelCache 支持多个 key
	m.conn.DelCache(ctx, patterns...)
}

// CountByCreatorInRange 统计某个创建者在时间范围内的任务数量
func (m *defaultBountyTaskDataModel) CountByCreatorInRange(ctx context.Context, creatorUserId int64, start, end int64) (int64, error) {
	filter := bson.M{
		"creator_user_id": creatorUserId,
		"created_at":      bson.M{"$gte": start, "$lt": end},
	}
	return m.conn.CountDocuments(ctx, filter)
}

// CountByCreator 统计某个创建者的累计任务数量
func (m *defaultBountyTaskDataModel) CountByCreator(ctx context.Context, creatorUserId int64) (int64, error) {
	filter := bson.M{
		"creator_user_id": creatorUserId,
	}
	return m.conn.CountDocuments(ctx, filter)
}

// DeleteByStatusBefore 删除指定状态且时间字段早于 beforeTs 的任务（时间字段优先 completed_at，否则用 updated_at）
func (m *defaultBountyTaskDataModel) DeleteByStatusBefore(ctx context.Context, status BountyTaskStatus, beforeTs int64) (int64, error) {
	filter := bson.M{
		"status": int32(status),
		"$or": []bson.M{
			{"completed_at": bson.M{"$gt": int64(0), "$lt": beforeTs}},
			{"completed_at": bson.M{"$exists": false}, "updated_at": bson.M{"$lt": beforeTs}},
		},
	}
	res, err := m.conn.DeleteMany(ctx, filter)
	if err != nil {
		return 0, err
	}
	m.clearAllCaches(ctx)
	return res, nil
}

// DeleteByStatusesBefore 删除多个状态且 updated/completed 在 beforeTs 前的任务
func (m *defaultBountyTaskDataModel) DeleteByStatusesBefore(ctx context.Context, statuses []BountyTaskStatus, beforeTs int64) (int64, error) {
	if len(statuses) == 0 {
		return 0, nil
	}
	inArr := make([]int32, 0, len(statuses))
	for _, s := range statuses {
		inArr = append(inArr, int32(s))
	}
	filter := bson.M{
		"status": bson.M{"$in": inArr},
		"$or": []bson.M{
			{"completed_at": bson.M{"$gt": int64(0), "$lt": beforeTs}},
			{"completed_at": bson.M{"$exists": false}, "updated_at": bson.M{"$lt": beforeTs}},
		},
	}
	res, err := m.conn.DeleteMany(ctx, filter)
	if err != nil {
		return 0, err
	}
	m.clearAllCaches(ctx)
	return res, nil
}

// PinTask 置顶任务
func (m *defaultBountyTaskDataModel) PinTask(ctx context.Context, taskId int64, duration int64) error {
	now := time.Now().Unix()
	update := bson.M{
		"$set": bson.M{
			"pinned_at":  now,
			"updated_at": now,
		},
	}

	// 如果 duration > 0，设置过期时间；否则设置为0表示永久置顶
	if duration > 0 {
		update["$set"].(bson.M)["pinned_until"] = now + duration
	} else {
		update["$set"].(bson.M)["pinned_until"] = int64(0) // 永久置顶
	}

	// 先获取任务数据，以便更新后清除精确的缓存
	task, err := m.FindByTaskId(ctx, taskId)
	if err != nil {
		return fmt.Errorf("获取任务数据失败: %v", err)
	}

	filter := bson.M{"task_id": taskId}
	_, err = m.conn.UpdateOneNoCache(ctx, filter, update)
	if err == nil {
		// 清除相关缓存
		m.clearRelatedCaches(ctx, task)
	}
	return err
}

// UnpinTask 取消置顶
func (m *defaultBountyTaskDataModel) UnpinTask(ctx context.Context, taskId int64) error {
	now := time.Now().Unix()
	update := bson.M{
		"$set": bson.M{
			"pinned_at":    int64(0),
			"pinned_until": int64(0),
			"updated_at":   now,
		},
	}

	// 先获取任务数据，以便更新后清除精确的缓存
	task, err := m.FindByTaskId(ctx, taskId)
	if err != nil {
		return fmt.Errorf("获取任务数据失败: %v", err)
	}

	filter := bson.M{"task_id": taskId}
	_, err = m.conn.UpdateOneNoCache(ctx, filter, update)
	if err == nil {
		// 清除相关缓存
		m.clearRelatedCaches(ctx, task)
	}
	return err
}

// FindPinnedTasks 查询置顶任务
func (m *defaultBountyTaskDataModel) FindPinnedTasks(ctx context.Context, page, pageSize int32) ([]*BountyTaskData, int64, error) {
	now := time.Now().Unix()
	filter := bson.M{
		"pinned_at": bson.M{"$gt": 0}, // 已置顶
		"$or": []bson.M{
			{"pinned_until": int64(0)},           // 永久置顶
			{"pinned_until": bson.M{"$gt": now}}, // 未过期
		},
	}

	skip := (page - 1) * pageSize
	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(pageSize)).
		SetSort(bson.M{"pinned_at": -1, "created_at": -1}) // 按置顶时间倒序，然后按创建时间倒序

	// 使用缓存键
	key := prefixBountyTaskDataCacheKey + "pinned:page:" + strconv.Itoa(int(page)) + ":size:" + strconv.Itoa(int(pageSize))

	var tasks []*BountyTaskData
	var total int64

	// 查询置顶任务列表 - 先尝试从缓存获取
	err := m.conn.GetCache(key, &tasks)
	if err != nil || tasks == nil {
		// 缓存未命中，从数据库查询
		err = m.conn.Find(ctx, &tasks, filter, opts)
		if err != nil {
			return nil, 0, err
		}
		// 将结果存入缓存
		m.conn.SetCache(key, tasks)
	}

	// 统计总数
	total, err = m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// FindPublicTasksExcludingCreators 查询公开任务，排除指定创建者
func (m *defaultBountyTaskDataModel) FindPublicTasksExcludingCreators(ctx context.Context, status BountyTaskStatus, excludedCreatorIDs []int64, page, pageSize int32) ([]*BountyTaskData, int64, error) {
	filter := bson.M{
		"status": int32(status),
	}
	if len(excludedCreatorIDs) > 0 {
		filter["creator_user_id"] = bson.M{"$nin": excludedCreatorIDs}
	}

	skip := (page - 1) * pageSize
	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	var tasks []*BountyTaskData
	if err := m.conn.Find(ctx, &tasks, filter, opts); err != nil {
		return nil, 0, err
	}
	total, err := m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, nil
}

// InitManageStatsIfAbsentByTaskId 若 manage_stats 为空则进行初始化，避免并发自增写入 null
func (m *defaultBountyTaskDataModel) InitManageStatsIfAbsentByTaskId(ctx context.Context, taskId int64) error {
	// 无 upsert 选项的封装，改为先查再设，避免 undefined: options.Update
	task, err := m.FindByTaskId(ctx, taskId)
	if err != nil {
		return err
	}
	if task != nil && task.ManageStats != nil {
		return nil
	}
	initStats := bson.M{
		"task_id":           taskId,
		"view_count":        int64(0),
		"in_progress_count": int64(0),
		"approved_count":    int64(0),
		"rejected_count":    int64(0),
		"pending_count":     int64(0),
	}
	update := bson.M{
		"$set": bson.M{
			"manage_stats": initStats,
			"updated_at":   time.Now().Unix(),
		},
	}
	_, err = m.UpdateWithOperatorsByTaskIdWithData(ctx, task, update)
	return err
}

// AddViewByTaskId 对 manage_stats.view_count 做原子自增；若结构体缺失则先初始化
func (m *defaultBountyTaskDataModel) AddViewByTaskId(ctx context.Context, taskId int64, delta int64) (*mongo.UpdateResult, error) {
	if delta == 0 {
		delta = 1
	}
	// 先确保结构存在
	_ = m.InitManageStatsIfAbsentByTaskId(ctx, taskId)
	// 再执行原子自增
	filter := bson.M{"task_id": taskId}
	update := bson.M{
		"$inc": bson.M{"manage_stats.view_count": delta},
		"$set": bson.M{"updated_at": time.Now().Unix()},
	}
	res, err := m.conn.UpdateOneNoCache(ctx, filter, update)
	if err == nil {
		// 清理该任务相关缓存
		if task, e := m.FindByTaskId(ctx, taskId); e == nil && task != nil {
			m.clearRelatedCaches(ctx, task)
		}
	}
	return res, err
}

// FindExpiredPinnedTasks 查询过期置顶任务
func (m *defaultBountyTaskDataModel) FindExpiredPinnedTasks(ctx context.Context) ([]*BountyTaskData, error) {
	now := time.Now().Unix()
	filter := bson.M{
		"pinned_at": bson.M{"$gt": 0}, // 已置顶
		"pinned_until": bson.M{
			"$gt": 0,   // 不是永久置顶
			"$lt": now, // 已过期
		},
	}

	opts := options.Find().SetSort(bson.M{"pinned_until": 1}) // 按过期时间升序

	var tasks []*BountyTaskData
	err := m.conn.Find(ctx, &tasks, filter, opts)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// CleanExpiredPinnedTasks 清理过期置顶任务
func (m *defaultBountyTaskDataModel) CleanExpiredPinnedTasks(ctx context.Context) (int64, error) {
	now := time.Now().Unix()
	update := bson.M{
		"$set": bson.M{
			"pinned_at":    int64(0),
			"pinned_until": int64(0),
			"updated_at":   now,
		},
	}

	filter := bson.M{
		"pinned_at": bson.M{"$gt": 0}, // 已置顶
		"pinned_until": bson.M{
			"$gt": 0,   // 不是永久置顶
			"$lt": now, // 已过期
		},
	}

	res, err := m.conn.UpdateMany(ctx, []string{}, filter, update)
	if err != nil {
		return 0, err
	}

	// 清除所有任务相关的缓存（因为批量更新会影响列表查询）
	m.clearAllCaches(ctx)

	return res.ModifiedCount, nil
}

// admin
func (m *defaultBountyTaskDataModel) List(ctx context.Context, page, pageSize int32, filters map[string]interface{}) ([]*BountyTaskData, int32, error) {
	filter := bson.M{}
	for k, v := range filters {
		filter[k] = v
	}

	skip := (page - 1) * pageSize
	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(pageSize)).SetSort(bson.M{"created_at": -1})

	var tasks []*BountyTaskData
	err := m.conn.Find(ctx, &tasks, filter, opts)
	if err != nil {
		return nil, 0, err
	}

	total, err := m.conn.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return tasks, int32(total), nil
}
