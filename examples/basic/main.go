package main

import (
	"context"
	"fmt"
	"log"

	"sap-gui-mcp/sapgui"
	"sap-gui-mcp/utils"
)

func main() {
	fmt.Println("SAP GUI SDK 基本使用示例")
	fmt.Println("========================")

	// 1. 创建 SAP GUI 应用程序实例
	execution := utils.NewComExecutionContext(context.Background(), utils.ComTaskPolicyBounded)
	app, err := sapgui.NewGuiApplication(execution)
	if err != nil {
		log.Fatalf("创建 SAP GUI 应用程序失败: %v", err)
	}
	defer app.Release()

	fmt.Println("✓ SAP GUI 应用程序创建成功")

	// 2. 登录到 SAP 系统
	// 注意：需要根据实际情况修改参数
	system := "S4X"             // SAP Logon 中的连接名称
	client := "800"             // 客户端
	user := "your_user"         // 用户名
	password := "your_password" // 密码
	language := "ZH"            // 语言

	fmt.Printf("正在登录到系统 %s...\n", system)
	session, err := login(app, system, client, user, password, language)
	if err != nil {
		log.Fatalf("登录失败: %v", err)
	}
	defer session.Release()

	fmt.Println("✓ 登录成功")

	// 3. 获取会话信息
	title, err := session.Title()
	if err != nil {
		log.Printf("获取窗口标题失败: %v", err)
	} else {
		fmt.Printf("当前窗口标题: %s\n", title)
	}

	// 4. 执行事务代码
	tcode := "SE38" // ABAP 编辑器
	fmt.Printf("执行事务代码: %s\n", tcode)
	err = session.ExecuteTransaction(tcode)
	if err != nil {
		log.Printf("执行事务代码失败: %v", err)
	} else {
		fmt.Println("✓ 事务代码执行成功")
	}

	// 5. 等待处理完成
	fmt.Println("等待处理完成...")
	err = session.WaitForProcessing(3) // 等待3秒
	if err != nil {
		log.Printf("等待处理失败: %v", err)
	}

	// 6. 获取状态栏文本
	status, err := session.StatusBarText()
	if err != nil {
		log.Printf("获取状态栏文本失败: %v", err)
	} else {
		fmt.Printf("状态栏: %s\n", status)
	}

	// 7. 查找并操作界面元素示例
	// 查找事务代码输入字段
	fmt.Println("查找事务代码输入字段...")
	okcdField, err := session.FindById("wnd[0]/tbar[0]/okcd")
	if err != nil {
		log.Printf("查找事务代码字段失败: %v", err)
	} else {
		// 转换为文本字段类型
		textField := okcdField.AsGuiTextField()
		currentValue, err := textField.Text()
		if err != nil {
			log.Printf("获取字段值失败: %v", err)
		} else {
			fmt.Printf("当前事务代码字段值: %s\n", currentValue)
		}
	}

	// 8. 查找工具栏按钮示例
	fmt.Println("查找工具栏按钮...")
	button, err := session.FindById("wnd[0]/tbar[0]/btn[3]")
	if err != nil {
		log.Printf("查找按钮失败: %v", err)
	} else {
		btn := button.AsGuiButton()
		caption, err := btn.Text()
		if err != nil {
			log.Printf("获取按钮标题失败: %v", err)
		} else {
			fmt.Printf("按钮标题: %s\n", caption)
		}
	}

	// 9. 类型自动转换示例
	fmt.Println("类型自动转换示例...")
	component, err := session.FindById("wnd[0]/tbar[0]/okcd")
	if err == nil {
		specificType := component.ToSpecificType()
		switch v := specificType.(type) {
		case *sapgui.GuiTextField:
			fmt.Println("组件已自动转换为 GuiTextField")
			text, _ := v.Text()
			fmt.Printf("字段值: %s\n", text)
		case *sapgui.GuiButton:
			fmt.Println("组件已自动转换为 GuiButton")
		case *sapgui.GuiComponent:
			fmt.Println("组件保持为通用 GuiComponent")
		default:
			fmt.Printf("组件转换为未知类型: %T\n", v)
		}
	}

	fmt.Println("\n示例执行完成！")
	fmt.Println("注意事项：")
	fmt.Println("1. 实际使用中需要处理错误和异常")
	fmt.Println("2. 确保 SAP GUI 已安装并启用脚本")
	fmt.Println("3. 根据实际情况调整元素 ID 和参数")
	fmt.Println("4. 使用完毕后务必释放资源")
}
