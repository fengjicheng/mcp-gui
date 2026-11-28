package main

import (
	"context"
	"fmt"
	"log"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

func main() {
	fmt.Println("SAP GUI SDK 简单登录示例")
	fmt.Println("========================")

	// 创建 SAP GUI 应用程序实例
	execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
	app, err := sapgui.NewGuiApplication(execution)
	if err != nil {
		log.Fatalf("创建 SAP GUI 应用程序失败: %v", err)
	}
	defer app.Release()

	// 登录参数（请根据实际情况修改）
	loginParams := struct {
		System   string
		Client   string
		User     string
		Password string
		Language string
	}{
		System:   "S4X",
		Client:   "800",
		User:     "your_user",
		Password: "your_password",
		Language: "ZH",
	}

	fmt.Printf("正在登录到系统: %s\n", loginParams.System)
	fmt.Printf("客户端: %s, 用户: %s\n", loginParams.Client, loginParams.User)

	// 执行登录
	session, err := login(
		app,
		loginParams.System,
		loginParams.Client,
		loginParams.User,
		loginParams.Password,
		loginParams.Language,
	)
	if err != nil {
		log.Fatalf("登录失败: %v", err)
	}
	defer session.Release()

	fmt.Println("✓ 登录成功！")

	// 显示会话信息
	title, _ := session.Title()
	status, _ := session.StatusBarText()

	fmt.Printf("窗口标题: %s\n", title)
	fmt.Printf("状态栏: %s\n", status)

	// 检查 SAP GUI 版本
	major, _ := app.MajorVersion()
	minor, _ := app.MinorVersion()
	patch, _ := app.Patchlevel()

	fmt.Printf("SAP GUI 版本: %d.%d.%d\n", major, minor, patch)

	// 示例：执行事务代码
	fmt.Println("\n执行事务代码示例:")

	// 执行 SE38 (ABAP 编辑器)
	err = session.ExecuteTransaction("SE38")
	if err != nil {
		log.Printf("执行事务代码 SE38 失败: %v", err)
	} else {
		fmt.Println("✓ SE38 执行成功")
	}

	// 等待一下
	session.WaitForProcessing(2)

	// 执行 SE11 (数据字典)
	err = session.ExecuteTransaction("SE11")
	if err != nil {
		log.Printf("执行事务代码 SE11 失败: %v", err)
	} else {
		fmt.Println("✓ SE11 执行成功")
	}

	fmt.Println("\n登录示例完成！")
}
