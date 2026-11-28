package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiContainer 继承自 GuiComponent
// 不需要重新定义 _component，直接复用父类的
type GuiContainer struct {
	GuiComponent
}

// NewGuiContainer 获取 SAP GUI 自动化根对象的容器实例
// 这本质上是 NewGuiComponent 的一个包装，直接将其包装成 Container 类型
func NewGuiContainer() (*GuiContainer, error) {
	// 1. 先通过基类的单例工厂获取基础组件
	comp, err := NewGuiComponent()
	if err != nil {
		return nil, err
	}

	// 2. 将其包装进 Container 并返回
	// 此时底层共享的是同一个 comObj 指针
	return &GuiContainer{
		GuiComponent: *comp,
	}, nil
}

// FindById 通过ID查找子组件
func (g *GuiContainer) FindById(id string, raise ...bool) (*GuiComponent, error) {
	// 1. 检查父类对象是否存在

	// 2. 处理可选参数
	// 注意：Go-ole 传参给 SAP 时，SAP 的 Optional 参数行为比较怪异
	// 有时直接传值即可，这里保持你的逻辑
	args := []interface{}{id}
	if len(raise) > 0 {
		args = append(args, raise[0])
	}

	// 3. 调用方法
	// 注意：这里使用的是 g.comObj (来自父类 GuiComponent)
	result, err := utils.CallMethodValue(g.comObj, "FindById", args...)
	if err != nil {
		// 如果 SAP 抛出未找到异常，且我们需要忽略它
		if len(raise) > 0 && !raise[0] {
			return nil, nil
		}
		return nil, fmt.Errorf("FindById failed: %v", err)
	}

	// 4. 获取结果 Dispatch
	dispatch, ok := result.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindById result is not ComLocator")
	}

	// 5. 【关键修正】：不要调用单例工厂，而是创建一个新的普通结构体
	return newGuiComponentFromCOMRef(dispatch), nil
}

// GetChildren 获取容器的所有直接子元素
func (g *GuiContainer) Children() (*GuiComponentCollection, error) {
	return NewGuiComponentCollectionFromRef(utils.NewComLocatorProperty(g.comObj, "Children")), nil
}

// FindByName 通过名称查找子组件
// name: 要查找的组件名称
// typ: 组件类型（可选），如 "GuiButton", "GuiTextField" 等
// raise: 是否抛出异常（可选），默认为 true
func (g *GuiContainer) FindByName(name string, typ ...interface{}) (*GuiComponent, error) {

	// 处理可选参数
	args := []interface{}{name}
	if len(typ) > 0 {
		args = append(args, typ[0])
	}

	result, err := utils.CallMethodValue(g.comObj, "FindByName", args...)
	if err != nil {
		return nil, fmt.Errorf("FindByName failed for '%s': %v", name, err)
	}

	dispatch, ok := result.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindByName result is not ComLocator")
	}
	return newGuiComponentFromCOMRef(dispatch), nil
}

// FindByIdEx 通过扩展 ID 查找组件
// id: 组件 ID
// raise: 是否抛出异常（可选），默认为 true
func (g *GuiContainer) FindByIdEx(id string, raise ...bool) (*GuiComponent, error) {

	args := []interface{}{id}
	if len(raise) > 0 {
		args = append(args, raise[0])
	}

	result, err := utils.CallMethodValue(g.comObj, "FindByIdEx", args...)
	if err != nil {
		// 如果不需要抛出异常且未找到，返回 nil
		if len(raise) > 0 && !raise[0] {
			return nil, nil
		}
		return nil, fmt.Errorf("FindByIdEx failed for '%s': %v", id, err)
	}

	dispatch, ok := result.(*utils.ComLocator)
	if !ok {
		return nil, fmt.Errorf("FindByIdEx result is not ComLocator")
	}
	return newGuiComponentFromCOMRef(dispatch), nil
}

// GetAllChildren 递归获取所有子组件
// includeSelf: 是否包含当前组件自身
func (g *GuiContainer) GetAllChildren(includeSelf bool) ([]*GuiComponent, error) {

	var results []*GuiComponent
	if includeSelf {
		results = append(results, &g.GuiComponent)
	}

	children, err := g.Children()
	if err != nil {
		return nil, err
	}
	defer children.Release()

	count, countErr := children.Count()
	if countErr != nil {
		return nil, fmt.Errorf("count container children: %w", countErr)
	}
	for i := 0; i < int(count); i++ {
		child, err := children.ElementAt(i)
		if err != nil {
			continue // 跳过错误，继续处理其他子组件
		}

		results = append(results, child)

		// 检查子组件是否为容器，如果是则递归获取
		containerType, containerErr := child.ContainerType()
		if containerErr == nil && containerType != "0" {
			container := &GuiContainer{GuiComponent: *child}
			childChildren, err := container.GetAllChildren(false)
			if err == nil {
				results = append(results, childChildren...)
			}
		}
	}

	return results, nil
}

// FindAllByName 查找所有匹配名称的组件
// name: 要查找的组件名称
// typ: 组件类型（可选）
func (g *GuiContainer) FindAllByName(name string, typ ...interface{}) ([]*GuiComponent, error) {
	allChildren, err := g.GetAllChildren(false)
	if err != nil {
		return nil, err
	}

	var results []*GuiComponent
	for _, child := range allChildren {
		childName, nameErr := child.Name()
		if nameErr == nil && childName == name {
			// 如果指定了类型，检查类型是否匹配
			if len(typ) > 0 {
				childType := child.Type()
				typeStr := fmt.Sprintf("%v", typ[0])
				if childType == typeStr {
					results = append(results, child)
				}
			} else {
				results = append(results, child)
			}
		}
	}

	return results, nil
}
