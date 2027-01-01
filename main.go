package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"hands/api"
	"hands/api/legacy"
	"hands/cli"
	"hands/config"
	"hands/device"
	"hands/device/models"
	"hands/internal/web"
)

// 初始化服务
func initService() {
	log.Printf("🔧 服务配置：")
	log.Printf("   - CAN 服务 URL: %s", config.Config.CanServiceURL)
	log.Printf("   - Web 端口: %s", config.Config.WebPort)
	log.Printf("   - 可用接口: %v", config.Config.AvailableInterfaces)
	log.Printf("   - 默认接口: %s", config.Config.DefaultInterface)

	log.Println("✅ 控制服务初始化完成")
}

func printUsage() {
	fmt.Println("CAN Control Service with Hand Type Support")
	fmt.Println("Usage:")
	fmt.Println("  -can-url string         CAN 服务的 URL (default: http://127.0.0.1:5260)")
	fmt.Println("  -port string            Web 服务的端口 (default: 9099)")
	fmt.Println("  -interface string       默认 CAN 接口")
	fmt.Println("  -can-interfaces string  支持的 CAN 接口列表，用逗号分隔")
	fmt.Println("")
	fmt.Println("Environment Variables:")
	fmt.Println("  CAN_SERVICE_URL        CAN 服务的 URL")
	fmt.Println("  WEB_PORT              Web 服务的端口")
	fmt.Println("  DEFAULT_INTERFACE     默认 CAN 接口")
	fmt.Println("  CAN_INTERFACES        支持的 CAN 接口列表，用逗号分隔")
	fmt.Println("")
	fmt.Println("New Features:")
	fmt.Println("  - Support for left/right hand configuration")
	fmt.Println("  - Dynamic CAN ID assignment based on hand type")
	fmt.Println("  - Hand type API endpoints")
	fmt.Println("  - Enhanced logging with hand type information")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  ./control-service -can-interfaces can0,can1,vcan0")
	fmt.Println("  ./control-service -interface can1 -can-interfaces can0,can1")
	fmt.Println("  CAN_INTERFACES=can0,can1,vcan0 ./control-service")
	fmt.Println("  CAN_SERVICE_URL=http://localhost:5260 ./control-service")
}

func main() {
	// 检查是否请求帮助
	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		printUsage()
		return
	}

	// 解析配置
	config.Config = cli.ParseConfig()

	// 验证配置
	if len(config.Config.AvailableInterfaces) == 0 {
		log.Fatal("❌ 没有可用的 CAN 接口")
	}

	if config.Config.DefaultInterface == "" {
		log.Fatal("❌ 没有设置默认 CAN 接口")
	}

	log.Printf("🚀 启动 CAN 控制服务 (支持左右手配置)")

	// 初始化服务
	initService()

	mux := http.NewServeMux()

	models.RegisterDeviceTypes()

	deviceManager := device.NewDeviceManager()

	// 设置 API 路由
	api.NewServer(deviceManager).SetupRoutes(mux)
	legacyServer, err := legacy.NewLegacyServer(deviceManager)
	if err != nil {
		log.Fatalf("❌ 初始化旧版 API 失败: %v", err)
	}
	legacyServer.SetupRoutes(mux)

	// 启动服务器
	log.Printf("🌐 CAN 控制服务运行在 http://localhost:%s", config.Config.WebPort)
	log.Printf("📡 连接到 CAN 服务: %s", config.Config.CanServiceURL)
	log.Printf("🎯 默认接口: %s", config.Config.DefaultInterface)
	log.Printf("🔌 可用接口: %v", config.Config.AvailableInterfaces)
	log.Printf("🤖 支持左右手动态配置")

	if err := http.ListenAndServe(":"+config.Config.WebPort, web.Handler(mux)); err != nil {
		log.Fatalf("❌ 服务启动失败: %v", err)
	}
}
