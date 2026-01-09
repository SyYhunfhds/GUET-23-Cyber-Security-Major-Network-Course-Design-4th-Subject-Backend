package utilities

import "reflect"

/*
Req2Record 利用反射将请求参数转换为数据库记录
*/
func Req2Record(req any, record any) {
	reqValue := reflect.ValueOf(req)
	recordValue := reflect.ValueOf(record).Elem()

	// 确保 req 是指针或值类型
	if reqValue.Kind() == reflect.Ptr {
		reqValue = reqValue.Elem()
	}

	// 遍历 req 的字段，只复制存在的字段
	for i := 0; i < reqValue.NumField(); i++ {
		field := reqValue.Field(i)
		fieldName := reqValue.Type().Field(i).Name

		// 查找 record 中同名字段
		if recordField := recordValue.FieldByName(fieldName); recordField.IsValid() && recordField.CanSet() {
			recordField.Set(field)
		}
	}
}

// Left2Right 利用反射将 left 的字段复制到 right 中
//
// 仅拷贝二者共有的字段
func Left2Right(left any, right any) {
	leftValue := reflect.ValueOf(left)
	rightValue := reflect.ValueOf(right).Elem()

	// 确保 left 是指针或值类型
	if leftValue.Kind() == reflect.Ptr {
		leftValue = leftValue.Elem()
	}

	// 遍历 left 的字段，只复制存在的字段
	for i := 0; i < leftValue.NumField(); i++ {
		field := leftValue.Field(i)
		fieldName := leftValue.Type().Field(i).Name

		if rightField := rightValue.FieldByName(fieldName); rightField.IsValid() && rightField.CanSet() {
			rightField.Set(field)
		}
	}
}
