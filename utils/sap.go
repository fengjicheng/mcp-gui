//go:build windows
// +build windows

package utils

import (
	"encoding/xml"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// getSapExe 从 Windows 注册表查找指定 SAP 可执行文件路径。
// 依次检查 64 位和 Wow6432Node 注册表位置，找不到时返回最后一次错误上下文。
func getSapExe(exeName string) (string, error) {
	paths := []string{
		`SOFTWARE\SAP\SAP Shared`,
		`SOFTWARE\Wow6432Node\SAP\SAP Shared`,
	}

	var lastErr error
	for _, regPath := range paths {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, regPath, registry.READ)
		if err != nil {
			lastErr = err
			continue
		}

		value, _, err := key.GetStringValue("SAPsysdir")
		key.Close()
		if err != nil {
			lastErr = err
			continue
		}

		loc := filepath.Join(value, exeName)
		if _, err := os.Stat(loc); os.IsNotExist(err) {
			lastErr = fmt.Errorf("%s not found", exeName)
			continue
		}

		slog.Debug("SAPsysdir found", "path", regPath, "value", value)
		return loc, nil
	}

	return "", fmt.Errorf("SAPsysdir not found in registry: %w", lastErr)
}

// GetSapGuiExe 返回 saplogon.exe 的安装路径。
func GetSapGuiExe() (string, error) {
	return getSapExe("saplogon.exe")
}

// IsSapGuiRunning 判断 saplogon.exe 是否正在运行。
// 进程快照句柄会在函数内关闭；枚举失败时按"未运行"处理并记录 debug 日志。
func IsSapGuiRunning() bool {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		slog.Debug("failed to create process snapshot", "error", err)
		return false
	}
	defer windows.CloseHandle(snapshot)

	var procEntry windows.ProcessEntry32
	procEntry.Size = uint32(unsafe.Sizeof(procEntry))

	if err := windows.Process32First(snapshot, &procEntry); err != nil {
		slog.Debug("failed to enumerate processes", "error", err)
		return false
	}

	for {
		if strings.EqualFold(windows.UTF16ToString(procEntry.ExeFile[:]), "saplogon.exe") {
			return true
		}
		if err := windows.Process32Next(snapshot, &procEntry); err != nil {
			return false
		}
	}
}

// getSapLocalConfigPath 从当前用户注册表读取 SAP 本地 Landscape 文件路径。
func getSapLocalConfigPath() (string, error) {
	keyPath := `Software\SAP\SAPLogon\LandscapeFilesLastUsed`
	valueName := "LandscapeFile"
	key, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.READ)
	if err != nil {
		return "", err
	}
	defer key.Close()

	value, _, err := key.GetStringValue(valueName)
	if err != nil {
		return "", err
	}
	return value, nil
}

// SapUILandscapeService 表示 SAP UI Landscape XML 中的一条 Service 连接配置。
type SapUILandscapeService struct {
	Name        string `xml:"name,attr"`
	Description string `xml:"description,attr"`
	SystemID    string `xml:"systemid,attr"`
	Server      string `xml:"server,attr"`
	Type        string `xml:"type,attr"`
	Uuid        string `xml:"uuid,attr"`
	Msid        string `xml:"msid,attr"`
}

// sapUILandscape 表示 SAP UI Landscape XML 的根结构。
type sapUILandscape struct {
	XMLName  xml.Name                `xml:"Landscape"`
	Services []SapUILandscapeService `xml:"Services>Service"`
}

// GetSapUILandscapeSystems 读取 SAPUILandscape.xml 中的 GUI 连接条目。
// Landscape 文件不存在时返回空切片，不把它视为错误。
func GetSapUILandscapeSystems() ([]SapUILandscapeService, error) {
	xmlPath, err := getSapLocalConfigPath()
	if err != nil {
		return nil, fmt.Errorf("get SAP UI Landscape file path failed: %w", err)
	}

	if _, err := os.Stat(xmlPath); os.IsNotExist(err) {
		slog.Debug("SAPUILandscape.xml does not exist", "path", xmlPath)
		return []SapUILandscapeService{}, nil
	}

	xmlData, err := os.ReadFile(xmlPath)
	if err != nil {
		return nil, fmt.Errorf("read SAPUILandscape.xml failed: %w", err)
	}

	var landscape sapUILandscape
	if err := xml.Unmarshal(xmlData, &landscape); err != nil {
		return nil, fmt.Errorf("parse SAPUILandscape.xml failed: %w", err)
	}

	slog.Debug("read systems from SAPUILandscape.xml", "count", len(landscape.Services))
	return landscape.Services, nil
}
