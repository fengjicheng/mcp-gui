//go:build windows
// +build windows

package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// maxSessionParentWalkDepth 是沿 Parent 链向上寻找 GuiSession 的深度上限。
// SAP GUI 组件树的实际深度远小于该值；触达上限意味着遇到畸形树，属防御性上限
// 而非可调参数，因此不进配置。
const maxSessionParentWalkDepth = 16

// locatorFallbackTarget 从 target 提取 ComLocator，如果不是则返回 nil。
// 用于构造新 ComLocator 时需要保留父级信息的场景。
func locatorFallbackTarget(target interface{}) *ComLocator {
	ref, _ := target.(*ComLocator)
	return ref
}

// resolveSessionDispatch 沿 Parent 链向上寻找 GuiSession。
// 返回值中的 bool 表示调用方是否拥有返回 session 引用并需要 Release。
func resolveSessionDispatch(disp *ole.IDispatch) (*ole.IDispatch, bool, error) {
	if disp == nil {
		return nil, false, errors.New(ErrComObjNil)
	}
	current := disp
	owned := false
	for depth := 0; depth < maxSessionParentWalkDepth && current != nil; depth++ {
		typeName, err := rawPropertyString(current, "Type")
		if err != nil {
			if owned {
				current.Release()
			}
			return nil, false, err
		}
		if strings.EqualFold(typeName, "GuiSession") {
			return current, owned, nil
		}
		parentVar, err := oleutil.GetProperty(current, "Parent")
		if owned {
			current.Release()
			owned = false
		}
		if err != nil {
			return nil, false, fmt.Errorf("read Parent property: %w", err)
		}
		parent := detachDispatch(parentVar)
		if parent == nil {
			return nil, false, nil
		}
		current = parent
		owned = true
	}
	if owned && current != nil {
		current.Release()
	}
	return nil, false, nil
}
