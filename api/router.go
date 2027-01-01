package api

import (
	"net/http"
	"time"

	"hands/device"
)

// Server API v2 服务器结构体
type Server struct {
	deviceManager *device.DeviceManager
	startTime     time.Time
	version       string
}

// NewServer 创建新的 API v1 服务器实例
func NewServer(deviceManager *device.DeviceManager) *Server {
	return &Server{
		deviceManager: deviceManager,
		startTime:     time.Now(),
		version:       "1.0.0",
	}
}

// SetupRoutes 设置 API v1 路由
func (s *Server) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "./static/index.html") })
	root := http.Dir("./static")
	files := http.FileServer(root)
	mux.Handle("GET /static/", http.StripPrefix("/static", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Missing static files previously returned an empty 404 without a content type.
		f, err := root.Open(r.URL.Path)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		f.Close()
		files.ServeHTTP(w, r)
	})))

	mux.HandleFunc("GET /api/v1/devices", s.handleGetDevices)
	mux.HandleFunc("POST /api/v1/devices", s.handleCreateDevice)
	mux.HandleFunc("GET /api/v1/devices/{deviceId}", s.handleGetDevice)
	mux.HandleFunc("DELETE /api/v1/devices/{deviceId}", s.handleDeleteDevice)
	mux.HandleFunc("PUT /api/v1/devices/{deviceId}/hand-type", s.handleSetHandType)

	mux.HandleFunc("POST /api/v1/devices/{deviceId}/poses/fingers", s.handleSetFingerPose)
	mux.HandleFunc("POST /api/v1/devices/{deviceId}/poses/palm", s.handleSetPalmPose)
	mux.HandleFunc("POST /api/v1/devices/{deviceId}/poses/reset", s.handleResetPose)
	mux.HandleFunc("GET /api/v1/devices/{deviceId}/poses/presets", s.handleGetPresetPose)
	mux.HandleFunc("POST /api/v1/devices/{deviceId}/poses/presets/{presetName}", s.handleSetPresetPose)

	mux.HandleFunc("GET /api/v1/devices/{deviceId}/animations", s.handleGetAnimations)
	mux.HandleFunc("POST /api/v1/devices/{deviceId}/animations/start", s.handleStartAnimation)
	mux.HandleFunc("POST /api/v1/devices/{deviceId}/animations/stop", s.handleStopAnimation)
	mux.HandleFunc("GET /api/v1/devices/{deviceId}/animations/status", s.handleAnimationStatus)

	mux.HandleFunc("GET /api/v1/devices/{deviceId}/sensors", s.handleGetSensors)

	mux.HandleFunc("GET /api/v1/devices/{deviceId}/status", s.handleGetDeviceStatus)

	mux.HandleFunc("GET /api/v1/system/models", s.handleGetSupportedModels)
	mux.HandleFunc("GET /api/v1/system/status", s.handleGetSystemStatus)
	mux.HandleFunc("GET /api/v1/system/health", s.handleHealthCheck)
}
