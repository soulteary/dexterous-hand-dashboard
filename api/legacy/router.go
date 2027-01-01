package legacy

import (
	"net/http"
	"time"

	"hands/device"
)

type LegacyServer struct {
	mapper    *InterfaceDeviceMapper
	startTime time.Time
}

// NewLegacyServer 创建新的兼容层 API 服务器实例
func NewLegacyServer(deviceManager *device.DeviceManager) (*LegacyServer, error) {
	mapper, err := NewInterfaceDeviceMapper(deviceManager)
	if err != nil {
		return nil, err
	}

	return &LegacyServer{
		mapper:    mapper,
		startTime: time.Now(),
	}, nil
}

// SetupRoutes 设置兼容层 API 路由
func (s *LegacyServer) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/legacy/hand-type", s.handleHandType)
	mux.HandleFunc("POST /api/legacy/fingers", s.handleFingers)
	mux.HandleFunc("POST /api/legacy/palm", s.handlePalm)
	mux.HandleFunc("POST /api/legacy/preset/{pose}", s.handlePreset)
	mux.HandleFunc("POST /api/legacy/animation", s.handleAnimation)
	mux.HandleFunc("GET /api/legacy/sensors", s.handleSensors)
	mux.HandleFunc("GET /api/legacy/status", s.handleStatus)
	mux.HandleFunc("GET /api/legacy/interfaces", s.handleInterfaces)
	mux.HandleFunc("GET /api/legacy/hand-configs", s.handleHandConfigs)
	mux.HandleFunc("GET /api/legacy/health", s.handleHealth)
}
