//go:build windows
// +build windows

package utils

// com_api.go 是 utils COM 层的包级 API 表面。
//
// 收录标准：调用方无需持有 ComManager 句柄即可使用的包级函数。它们的职责仅是
// 把调用转发给进程级单例的协作者，函数体应为单行 return。
//
// 不收录：任何含判断、循环、错误加工或状态访问的逻辑——那属于对应的协作者文件
// （调用管道在 com_methods.go，STA 派发在 sta_executor.go）。
//
// 判断依据：若某个新增的包级函数需要写第二行，说明它承担了转发之外的职责，
// 应该先在协作者上落地，再在此处加一行转发。

// Package-level convenience functions (从 com_methods.go 迁移)

// CallVoidMethod 使用全局 COM 管理器调用不返回值的方法。
func CallVoidMethod(target interface{}, name string, params ...interface{}) error {
	return GetComManager().pipeline.CallVoidMethod(target, name, params...)
}

// CallMethodValue 使用全局 COM 管理器调用方法并返回原始 interface{} 值。
func CallMethodValue(target interface{}, name string, params ...interface{}) (interface{}, error) {
	return GetComManager().pipeline.CallMethodValue(target, name, params...)
}

// GetPropertyValue 使用全局 COM 管理器读取属性并返回原始 interface{} 值。
func GetPropertyValue(target interface{}, name string, params ...interface{}) (interface{}, error) {
	return GetComManager().pipeline.GetPropertyValue(target, name, params...)
}

// CallMethodString 使用全局 COM 管理器调用方法并返回字符串。
func CallMethodString(target interface{}, name string, params ...interface{}) (string, error) {
	return GetComManager().pipeline.callMethodString(target, name, params...)
}

// CallLocatorMethod 使用全局 COM 管理器调用返回对象的方法并返回定位器。
func CallLocatorMethod(target interface{}, name string, params ...interface{}) (*ComLocator, error) {
	return GetComManager().pipeline.CallLocatorMethod(target, name, params...)
}

// CallMethodStringSlice 使用全局 COM 管理器调用方法并返回字符串切片。
func CallMethodStringSlice(target interface{}, name string, params ...interface{}) ([]string, error) {
	return GetComManager().pipeline.callMethodStringSlice(target, name, params...)
}

// GetLocatorProperty 使用全局 COM 管理器读取返回对象的属性并返回定位器。
func GetLocatorProperty(target interface{}, name string, params ...interface{}) (*ComLocator, error) {
	return GetComManager().pipeline.getLocatorProperty(target, name, params...)
}

// PutVoidProperty 使用全局 COM 管理器设置属性。
func PutVoidProperty(target interface{}, name string, params ...interface{}) error {
	return GetComManager().pipeline.PutVoidProperty(target, name, params...)
}

// GetBoolProperty 使用全局 COM 管理器读取 bool 属性。
func GetBoolProperty(target interface{}, propertyName string) (bool, error) {
	return GetComManager().pipeline.getPropertyBool(target, propertyName)
}

// GetInt32Property 使用全局 COM 管理器读取 int32 属性。
func GetInt32Property(target interface{}, propertyName string) (int32, error) {
	return GetComManager().pipeline.getPropertyInt32(target, propertyName)
}

// GetStringProperty 使用全局 COM 管理器读取字符串属性。
func GetStringProperty(target interface{}, propertyName string) (string, error) {
	return GetComManager().pipeline.getPropertyString(target, propertyName)
}
