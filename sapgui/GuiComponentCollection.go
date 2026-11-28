package sapgui

import (
	"fmt"

	"sap-gui-mcp/utils"
)

// GuiComponentCollection wraps a SAP GUI component collection without caching
// the collection COM proxy.
type GuiComponentCollection struct {
	GuiComponent
}

func newGuiComponentCollectionFromCOMRef(dispatch *utils.ComLocator) *GuiComponentCollection {
	return &GuiComponentCollection{
		GuiComponent: GuiComponent{comObj: newComLocatorFromCOMRef(dispatch)},
	}
}

func NewGuiComponentCollectionFromRef(ref *utils.ComLocator) *GuiComponentCollection {
	if ref == nil {
		return nil
	}
	return &GuiComponentCollection{
		GuiComponent: GuiComponent{comObj: ref},
	}
}

func (c *GuiComponentCollection) Count() (int32, error) {
	count, err := utils.GetInt32Property(c.comObj, "Count")
	if err != nil {
		return 0, fmt.Errorf("read component collection Count: %w", err)
	}
	if count < 0 {
		return 0, fmt.Errorf("component collection Count is negative: %d", count)
	}
	return count, nil
}

func (c *GuiComponentCollection) Length() (int32, error) {
	length, err := utils.GetInt32Property(c.comObj, "Length")
	if err != nil {
		return 0, fmt.Errorf("read component collection Length: %w", err)
	}
	if length < 0 {
		return 0, fmt.Errorf("component collection Length is negative: %d", length)
	}
	return length, nil
}

func (c *GuiComponentCollection) Type() string {
	res, err := utils.GetPropertyValue(c.comObj, "Type")
	if err != nil {
		return ""
	}
	return utils.VariantValueToString(res)
}

func (c *GuiComponentCollection) TypeAsNumber() int32 {
	res, err := utils.GetPropertyValue(c.comObj, "TypeAsNumber")
	if err != nil {
		return 0
	}
	val, _ := utils.ToInt32(res)
	return val
}

func (c *GuiComponentCollection) ElementAt(index int) (*GuiComponent, error) {
	if index < 0 {
		return nil, fmt.Errorf("ElementAt failed: index %d is negative", index)
	}
	count, err := c.Count()
	if err != nil {
		return nil, fmt.Errorf("ElementAt failed: %w", err)
	}
	if int32(index) >= count {
		return nil, fmt.Errorf("ElementAt failed: index %d out of range 0..%d", index, count-1)
	}
	ref, err := utils.CallLocatorMethod(c.comObj, "ElementAt", index)
	if err != nil {
		return nil, fmt.Errorf("ElementAt failed: %w", err)
	}
	return newGuiComponentFromCOMRef(ref), nil
}

func (c *GuiComponentCollection) Item(index interface{}) (*GuiComponent, error) {
	if intIndex, ok := index.(int); ok {
		if intIndex < 0 {
			return nil, fmt.Errorf("Item failed: index %d is negative", intIndex)
		}
		count, err := c.Count()
		if err != nil {
			return nil, fmt.Errorf("Item failed: %w", err)
		}
		if int32(intIndex) >= count {
			return nil, fmt.Errorf("Item failed: index %d out of range 0..%d", intIndex, count-1)
		}
	}
	ref, err := utils.CallLocatorMethod(c.comObj, "Item", index)
	if err != nil {
		return nil, fmt.Errorf("Item failed: %w", err)
	}
	return newGuiComponentFromCOMRef(ref), nil
}

func (c *GuiComponentCollection) Release() {
	c.comObj = nil
}
