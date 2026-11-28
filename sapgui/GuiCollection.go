package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiCollection 表示 SAP GUI 中的通用集合对象
// 与 GuiComponentCollection 不同，GuiCollection 的成员不一定是 GuiComponent 的扩展
// 用于将集合作为参数传递给脚本对象的方法
type GuiCollection struct {
	comObj     *utils.ComLocator
	replayRoot *utils.ComLocator
	items      []interface{}
}

// NewGuiCollection 创建一个新的 GuiCollection 对象
// 通常通过 GuiApplication.CreateGuiCollection() 调用，这里提供直接创建方法
func newGuiCollectionFromCOMRef(dispatch *utils.ComLocator) *GuiCollection {
	return &GuiCollection{
		comObj: newComLocatorFromCOMRef(dispatch),
	}
}

func NewGuiCollectionFromRef(ref *utils.ComLocator) *GuiCollection {
	if ref == nil {
		return nil
	}
	return &GuiCollection{comObj: ref}
}

// NewEmptyGuiCollection 创建一个空的 GuiCollection
// 注意：通常应该通过 GuiApplication.CreateGuiCollection() 创建
func NewEmptyGuiCollection(execution *utils.ComExecutionContext) (*GuiCollection, error) {
	// 创建应用程序实例以调用 CreateGuiCollection
	app, err := NewGuiApplication(execution)
	if err != nil {
		return nil, fmt.Errorf("create application: %w", err)
	}
	defer app.Release()

	return app.CreateGuiCollection()
}

func newReplayGuiCollection(appRef *utils.ComLocator) *GuiCollection {
	collection := &GuiCollection{
		replayRoot: appRef,
		items:      make([]interface{}, 0),
	}
	collection.rebuildReplayLocator()
	return collection
}

func (c *GuiCollection) rebuildReplayLocator() {
	c.comObj = utils.NewComLocatorMethodWithAddReplay(c.replayRoot, "CreateGuiCollection", &c.items)
}

// --- 集合基本方法 ---

// Add 向集合添加元素
func (c *GuiCollection) Add(item interface{}) error {
	if c.items != nil {
		c.items = append(c.items, item)
		c.rebuildReplayLocator()
		return nil
	}
	err := utils.CallVoidMethod(c.comObj, "Add", item)
	if err != nil {
		return fmt.Errorf("添加元素到集合失败: %v", err)
	}
	return nil
}

// Remove 从集合移除元素
func (c *GuiCollection) Remove(index int) error {
	if c.items != nil {
		if index < 0 || index >= len(c.items) {
			return fmt.Errorf("collection index %d out of range", index)
		}
		c.items = append(c.items[:index], c.items[index+1:]...)
		c.rebuildReplayLocator()
		return nil
	}
	err := utils.CallVoidMethod(c.comObj, "Remove", index)
	if err != nil {
		return fmt.Errorf("从集合移除元素失败: %v", err)
	}
	return nil
}

// Clear 清空集合
func (c *GuiCollection) Clear() error {
	if c.items != nil {
		c.items = c.items[:0]
		c.rebuildReplayLocator()
		return nil
	}
	err := utils.CallVoidMethod(c.comObj, "Clear")
	if err != nil {
		return fmt.Errorf("清空集合失败: %v", err)
	}
	return nil
}

// Count 获取集合元素数量
func (c *GuiCollection) Count() (int, error) {
	if c.items != nil {
		return len(c.items), nil
	}
	res, err := utils.GetPropertyValue(c.comObj, "Count")
	if err != nil {
		return 0, fmt.Errorf("获取集合数量失败: %v", err)
	}

	val, ok := utils.VariantAs[int32](res)
	if !ok {
		return 0, fmt.Errorf("集合数量类型无效: %T", res)
	}

	return int(val), nil
}

// Item 获取指定索引的元素
func (c *GuiCollection) Item(index int) (interface{}, error) {
	if c.items != nil {
		if index < 0 || index >= len(c.items) {
			return nil, fmt.Errorf("collection index %d out of range", index)
		}
		return c.items[index], nil
	}
	res, err := utils.CallMethodValue(c.comObj, "Item", index)
	if err != nil {
		return nil, fmt.Errorf("获取集合元素失败: %v", err)
	}

	return res, nil
}

// ElementAt 获取指定索引的元素
// 此方法与 Item 相同，为兼容 Microsoft Visual Basic 集合而添加
// API: ElementAt(Index As Long) As Variant
func (c *GuiCollection) ElementAt(index int) (interface{}, error) {
	if c.items != nil {
		return c.Item(index)
	}
	res, err := utils.CallMethodValue(c.comObj, "ElementAt", index)
	if err != nil {
		return nil, fmt.Errorf("get element at index %d failed: %v", index, err)
	}
	return res, nil
}

// Contains 检查集合是否包含指定元素
func (c *GuiCollection) Contains(item interface{}) (bool, error) {

	// 遍历集合查找元素
	count, err := c.Count()
	if err != nil {
		return false, err
	}

	for i := 0; i < count; i++ {
		current, err := c.Item(i)
		if err != nil {
			continue
		}

		// 简单比较，实际使用中可能需要更复杂的比较逻辑
		if fmt.Sprintf("%v", current) == fmt.Sprintf("%v", item) {
			return true, nil
		}
	}

	return false, nil
}

// ToArray 将集合转换为数组
func (c *GuiCollection) ToArray() ([]interface{}, error) {

	count, err := c.Count()
	if err != nil {
		return nil, err
	}

	var items []interface{}
	for i := 0; i < count; i++ {
		item, err := c.Item(i)
		if err != nil {
			// 跳过错误项
			continue
		}
		items = append(items, item)
	}

	return items, nil
}

// AddRange 添加多个元素到集合
func (c *GuiCollection) AddRange(items []interface{}) error {

	for _, item := range items {
		if err := c.Add(item); err != nil {
			return fmt.Errorf("添加元素失败: %v", err)
		}
	}

	return nil
}

// CreateFromArray 从数组创建集合
func CreateFromArray(execution *utils.ComExecutionContext, items []interface{}) (*GuiCollection, error) {
	collection, err := NewEmptyGuiCollection(execution)
	if err != nil {
		return nil, err
	}

	if err := collection.AddRange(items); err != nil {
		// 注意：这里不释放集合，调用者负责
		return nil, err
	}

	return collection, nil
}

// CreateFromComponents 从 GuiComponent 数组创建集合
func CreateFromComponents(execution *utils.ComExecutionContext, components []*GuiComponent) (*GuiCollection, error) {
	collection, err := NewEmptyGuiCollection(execution)
	if err != nil {
		return nil, err
	}

	for _, component := range components {
		if component != nil && component.comObj != nil {
			if err := collection.Add(component.comObj); err != nil {
				// 注意：这里不释放集合，调用者负责
				return nil, err
			}
		}
	}

	return collection, nil
}

// GetType 获取集合类型
func (c *GuiCollection) Type() (string, error) {
	res, err := utils.GetPropertyValue(c.comObj, "Type")
	if err != nil {
		return "", fmt.Errorf("获取集合类型失败: %v", err)
	}

	return utils.VariantValueToString(res), nil
}

// Release 释放集合的 COM 引用
func (c *GuiCollection) Release() {
	c.comObj = nil
	c.replayRoot = nil
	c.items = nil
}

// IsValid 检查集合是否有效
func (c *GuiCollection) IsValid() bool {
	return c.comObj != nil
}

// String 返回集合的字符串表示
func (c *GuiCollection) String() string {

	count, err := c.Count()
	if err != nil {
		return fmt.Sprintf("GuiCollection(获取数量失败: %v)", err)
	}

	return fmt.Sprintf("GuiCollection(Count=%d)", count)
}
