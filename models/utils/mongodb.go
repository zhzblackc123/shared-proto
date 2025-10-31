package utils

import "strings"

// ExtractDatabaseFromURI 从MongoDB URI中提取数据库名
func ExtractDatabaseFromURI(uri string) string {
	// 简单的提取逻辑，适用于 mongodb://host:port/database 格式
	// 更复杂的URI解析可以使用 mongo-driver 的解析功能
	if len(uri) == 0 {
		return ""
	}

	// 查找最后一个 '/' 的位置
	lastSlash := -1
	for i := len(uri) - 1; i >= 0; i-- {
		if uri[i] == '/' {
			lastSlash = i
			break
		}
	}

	// 如果没有找到 '/' 或者 '/' 后面没有内容，返回空字符串
	if lastSlash == -1 || lastSlash == len(uri)-1 {
		return ""
	}

	// 提取数据库名（去掉可能的查询参数）
	dbPart := uri[lastSlash+1:]
	if questionMark := strings.Index(dbPart, "?"); questionMark != -1 {
		dbPart = dbPart[:questionMark]
	}

	// 如果数据库名包含端口号（如 localhost:27017），说明没有数据库名
	if strings.Contains(dbPart, ":") {
		return ""
	}

	return dbPart
}

// RemoveDatabaseFromURI 从MongoDB URI中移除数据库名，返回基础连接字符串
func RemoveDatabaseFromURI(uri string) string {
	if len(uri) == 0 {
		return ""
	}

	// 查找最后一个 '/' 的位置
	lastSlash := -1
	for i := len(uri) - 1; i >= 0; i-- {
		if uri[i] == '/' {
			lastSlash = i
			break
		}
	}

	// 如果没有找到 '/'，返回原URI
	if lastSlash == -1 {
		return uri
	}

	// 检查 '/' 后面是否有数据库名
	dbPart := uri[lastSlash+1:]
	if questionMark := strings.Index(dbPart, "?"); questionMark != -1 {
		dbPart = dbPart[:questionMark]
	}

	// 如果 '/' 后面包含端口号（如 localhost:27017），说明没有数据库名，返回原URI
	if strings.Contains(dbPart, ":") {
		return uri
	}

	// 返回不包含数据库名的部分
	return uri[:lastSlash]
}
