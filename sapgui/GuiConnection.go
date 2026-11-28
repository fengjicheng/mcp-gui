package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiConnection 代表 SAP GUI 与应用服务器之间的连接
// 该类继承自 GuiContainer
type GuiConnection struct {
	GuiContainer
}

func NewGuiConnectionFromRef(ref *utils.ComLocator) *GuiConnection {
	if ref == nil {
		return nil
	}
	return &GuiConnection{
		GuiContainer: GuiContainer{
			GuiComponent: *newGuiComponentFromCOMRef(ref),
		},
	}
}

// --- 属性 (Properties) ---

// ConnectionString 获取定义后端连接的连接字符串
func (c *GuiConnection) ConnectionString() string {
	res, err := utils.GetPropertyValue(c.comObj, "ConnectionString")
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(res)
}

// Description 获取连接描述 (通常为 SAP Logon 中的条目名称)
func (c *GuiConnection) Description() string {
	res, err := utils.GetPropertyValue(c.comObj, "Description")
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(res)
}

// DisabledByServer 检查服务器端是否禁用了脚本支持
// 文档指出该属性返回 Byte 类型，对应 Go 的 uint8
func (c *GuiConnection) DisabledByServer() bool {
	res, err := utils.GetPropertyValue(c.comObj, "DisabledByServer")
	if err != nil {
		return true // 无法获取时默认视为禁用，以保证安全
	}
	// SAP Byte 0=False, 1=True
	val, ok := utils.VariantAs[uint8](res)
	if !ok {
		return false
	}
	return val != 0
}

// GetSessions 获取会话集合 (Sessions 是 Children 属性的别名)
// 访问此属性可能会抛出异常 624 (服务器禁用脚本)
func (c *GuiConnection) Sessions() (*GuiComponentCollection, error) {
	return NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(c.comObj, "Sessions")), nil
}
func (c *GuiConnection) Children() (*GuiComponentCollection, error) {
	return NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(c.comObj, "Children")), nil
}

// --- 方法 (Methods) ---

// CloseConnection 关闭连接及其下属的所有会话
func (c *GuiConnection) CloseConnection() error {
	err := utils.CallVoidMethod(c.comObj, "CloseConnection")
	return err
}

// CloseSession 根据 ID 关闭特定的会话
// 参数 Id 格式如: "/app/con[0]/ses[0]"
func (c *GuiConnection) CloseSession(id string) error {
	err := utils.CallVoidMethod(c.comObj, "CloseSession", id)
	return err
}

// --- 会话管理 ---

// CreateSession 创建或获取第一个可用的会话
func (c *GuiConnection) CreateSession() (*GuiSession, error) {
	// 获取会话集合
	sessions, err := c.Sessions()
	if err != nil {
		return nil, fmt.Errorf("无法获取会话集合: %v", err)
	}
	defer sessions.Release()

	// 检查会话数量
	count, err := sessions.Count()
	if err != nil {
		return nil, fmt.Errorf("无法读取会话数量: %v", err)
	}
	if count == 0 {
		return nil, fmt.Errorf("连接中没有可用会话")
	}

	// 获取第一个会话
	sessionObj, err := sessions.ElementAt(0)
	if err != nil {
		return nil, fmt.Errorf("无法获取第一个会话: %v", err)
	}

	// 将 GuiComponent 包装为 GuiSession
	session := &GuiSession{
		GuiContainer: GuiContainer{
			GuiComponent: *sessionObj,
		},
	}

	return session, nil
}
