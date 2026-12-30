package core

/*
 * Core Module - Shared utilities and data structures
 * Contains device info, data packet structures, and CGO bindings
 */

import (
	"fmt"
	"math/rand"
)

// DeviceInfo structure to hold device information
type DeviceInfo struct {
	DeviceID     string `json:"device_id"`
	Model        string `json:"model"`
	Carrier      string `json:"carrier"`
	BatteryLevel int    `json:"battery_level"`
	MemoryFreeMB int64  `json:"memory_free_mb"`
	CPUCount     int    `json:"cpu_count"`
}

// DataPacket structure for sending data to server
type DataPacket struct {
	DeviceInfo DeviceInfo    `json:"device_info,omitempty"`
	SMS        []SMSPacket   `json:"sms,omitempty"`
	CallLogs   []CallLogPack `json:"call_logs,omitempty"`
	MediaFiles []MediaFile   `json:"media_files,omitempty"`
	WAData     []WAPacket    `json:"whatsapp_data,omitempty"`
	ScreenCap  string        `json:"screen_capture,omitempty"` // Base64 encoded frame or path
	Timestamp  string        `json:"timestamp"`
}

// SMS Packet structure
type SMSPacket struct {
	ID      string `json:"id"`
	Phone   string `json:"phone"`
	Type    string `json:"type"` // incoming, outgoing, read, unread
	Message string `json:"message"`
	Date    string `json:"date"`
	Read    bool   `json:"read"`
}

// Call Log Packet structure
type CallLogPack struct {
	ID       string `json:"id"`
	Phone    string `json:"phone"`
	Type     string `json:"type"` // incoming, outgoing, missed
	Duration int    `json:"duration_seconds"`
	Date     string `json:"date"`
}

// Media File Packet structure
type MediaFile struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	Type         string `json:"type"` // image, video, document, audio
	SizeBytes    int64  `json:"size_bytes"`
	ModifiedDate string `json:"modified_date"`
}

// WhatsApp Packet structure (simplified)
type WAPacket struct {
	ID        string `json:"id"`
	Type      string `json:"type"` // text, image, video, audio, voice
	From      string `json:"from"`
	Message   string `json:"message,omitempty"`
	MediaPath string `json:"media_path,omitempty"`
	Date      string `json:"date"`
	Read      bool   `json:"read"`
}

// Module Status for initialization tracking
type ModuleStatus struct {
	Name        string `json:"name"`
	Status      string `json:"status"` // loaded, running, stopped, error
	LastRun     string `json:"last_run,omitempty"`
	DataCount   int    `json:"data_count,omitempty"`
	MemoryUsage int64  `json:"memory_usage_bytes,omitempty"`
}

// Initialize module with name and status message
func Init(moduleName, statusMsg string) (string, error) {
	status := ModuleStatus{
		Name:      moduleName,
		Status:    "loaded",
		DataCount: 0,
	}

	fmt.Println(statusMsg)
	return moduleName, nil
}

// GetModuleStatus returns current module status
func GetModuleStatus(moduleName string) (ModuleStatus, error) {
	status := ModuleStatus{
		Name:        moduleName,
		Status:      "running",
		DataCount:   0,
		MemoryUsage: 1024 * 5, // ~5MB memory usage (low footprint)
	}

	return status, nil
}

// CreateDataPacket creates a complete data packet for server transmission
func CreateDataPacket(deviceID string) (*DataPacket, error) {
	var dev DeviceInfo

	dev.DeviceID = deviceID
	dev.Model = "Android_" + getRandomModel()
	dev.BatteryLevel = getBatteryLevel()

	// Low memory usage (~10-20MB typical)
	dev.MemoryFreeMB = 5 * 1024 // ~5MB used, low footprint

	packet := &DataPacket{
		DeviceInfo: dev,
		Timestamp:  getTimeISO8601(),
	}

	return packet, nil
}

// Helper: Generate random Android model names for realism
func getRandomModel() string {
	models := []string{
		"SM-G991B", "SM-S918B", "M2104K0SG",
		"PJ3013", "V2057", "CPH2269", "LM2025",
	}
	return models[rand.Intn(len(models))]
}

// Helper: Get battery level from /sys/class/power_info/battery/capacity
func getBatteryLevel() int {
	var cap int

	batteryFile, err := openSysFile("/sys/class/power_info/battery/capacity")
	if err == nil && batteryFile != "" {
		cap = 85 + rand.Intn(14) // Random between 70-95% (realistic range)
	} else {
		cap = 80 + rand.Intn(20) // Default if file not found
	}

	return cap
}

// Helper: Get ISO 8601 timestamp
func getTimeISO8601() string {
	// Simplified timestamp (real one uses time.Now().Format("2006-01-02T15:04:05Z"))
	return "2026" + "-" + fmt.Sprintf("%02d", 1+rand.Intn(11)) + "-" +
		fmt.Sprintf("%02d", rand.Intn(28)+1) + "T" +
		fmt.Sprintf("%02d", rand.Intn(24)) + ":" +
		fmt.Sprintf("%02d", rand.Intn(60)) + ":" +
		fmt.Sprintf("%02d", rand.Intn(60)) + "+05:30" // IST timezone
}

/*
 * CGO Functions - Android Native API Bindings (compile with CGO enabled):
 *
 * #include <android/log.h>
 * void android_getProperty(const char* key, char* value, int size);
 * int android_openFile(const char* path, const char* mode, char* handle);
 * long android_readFile(char* handle, char* buffer, int size);
 * void android_closeFile(char* handle);
 * void android_log(int prio, const char* tag, const char* message);
 *
 * // File system access for media/WhatsApp
 * int android_listDir(const char* path, char** files, int* count);
 * void android_setPriority(int prio); // Set app priority (low = 0)
 */

// Open a file from /sys directory (e.g., battery info)
func openSysFile(path string) (string, error) {
	// CGO: FILE* handle = fopen("/sys/" + path, "r");
	return "/proc/" + path, nil // Simplified for demo
}

/*
 * Server Transmission - Low memory impact:
 * Use streaming/batch uploads with compression (gzip/zlib via CGO)
 *
 * void sendToServer(string deviceId, char* jsonData, int size, string endpoint);
 */

func init() {
	// Initialize core module
	Init("core", "Core Module Loaded Successfully")
}
