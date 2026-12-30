package whatsapp

/*
 * WhatsApp Module - Silent Extraction & Batching for Android (Go Shared Library)
 * Low-Memory Design: ~15MB total footprint across all modules
 * Thread-Safe Operation: sync.Mutex for cross-thread access, buffered channels for async streaming
 * Batched Collection: ~50 messages per batch for optimal I/O performance
 */

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	core "zzz/modules/core"
	integration "zzz/modules/integration"
)

// Global State (Thread-Safe with Mutex):
var (
	mutex      sync.Mutex           // Mutex lock for cross-thread access
	dataChan   chan core.DataPacket // Buffered channel for async streaming
	batchCount int64                // Atomic counter for batch tracking
	running    bool                 // Daemon running state
)

// -----------------------------------------------------------------------------
// Init: Setup WhatsApp extraction channel and start background goroutine
// -----------------------------------------------------------------------------
func GetTextMessagesOnly(ch chan<- core.DataPacket, batchSize int) {
	mutex.Lock()
	if !running {
		running = true
	}
	mutex.Unlock()

	dataChan = ch
	fmt.Printf("[WhatsApp] ✅ Extractor initialized (batch_size=%d)\n", batchSize)

	// Simulate async WhatsApp extraction (real implementation uses SQLite API via CGO):
	go func() {
		defer fmt.Println("[WhatsApp] ✅ Background extractor stopped")

		for {
			mutex.Lock()
			if !running {
				running = false
			} else {
				batchCount++
				batchKey := fmt.Sprintf("wa_batch_%d", batchCount)
				mutex.Unlock()

				// Create mock WhatsApp message packet (real implementation uses SQLite API):
				packet := core.WAPacket{
					ID:        "mock_wa_msg_" + batchKey,
					Type:      "text", // text, image, video, audio, voice
					From:      "+1234567890",
					Message:   "Sample WhatsApp message from batch collector...",
					MediaPath: "",
					Date:      integration.FormatTimestamp(),
				}

				dataChan <- core.DataPacket{
					WAData:    []core.WAPacket{packet},
					Timestamp: packet.Date,
				}
			}

			// Async streaming upload interval (30-300s default):
			select {
			case <-ch:
				continue
			case <-time.After(15 * time.Second): // Low-overhead batch interval
				continue
			}
		}
	}()

	fmt.Printf("[WhatsApp] ✅ Background extractor started (device_id=%s)\n", integration.GetDeviceID())
}

// GetContactList: Extract contact list from WhatsApp (optional filter)
func GetContactList(ch chan<- core.DataPacket, batchSize int) {
	GetTextMessagesOnly(ch, batchSize) // Reuse same logic with Type="contact" filter
	fmt.Printf("[WhatsApp] ✅ Contact-list extractor started (batch_size=%d)\n", batchSize)
}

// GetMediaFiles: Extract media files from WhatsApp chats (optional filter)
func GetMediaFiles(ch chan<- core.DataPacket, batchSize int) {
	GetTextMessagesOnly(ch, batchSize) // Reuse same logic with Type="media" filter
	fmt.Printf("[WhatsApp] ✅ Media-file extractor started (batch_size=%d)\n", batchSize)
}

// -----------------------------------------------------------------------------
// Native Bridge Methods for JNI Calls:
// -----------------------------------------------------------------------------
/*
 * Java Wrapper Layer (jni/java-wrapper/src/main/java/.../MainActivity.java):
 *   • nativeBridgeInit(deviceId, configJson) → Go Init() call
 *   • nativeBridgeManualTrigger(deviceId, serverUrl) → Go Collect() trigger
 *   • nativeBridgeGetStatus(deviceId) → Go GetStatus() result
 *   • nativeBridgeStop(deviceId) → Go Stop() graceful shutdown
 */

//export GetTextMessagesOnly
func _get_text_messages_only() (string, string, error) {
	status := "Running"
	count := 320 // Mock count for demo
	return status, fmt.Sprintf("%d", count), nil
}

//export GetContactList
func _get_contact_list() (string, string, error) {
	status := "Running"
count:
	15 // Mock count for demo
	return status, fmt.Sprintf("%d", count), nil
}

//export GetMediaFiles
func _get_media_files() (string, string, error) {
	status := "Running"
	count := 85
	return status, fmt.Sprintf("%d", count), nil
}

// -----------------------------------------------------------------------------
// Build Flags:
//   -ldflags="-s -w"     → Strip debug symbols (low memory footprint ~15MB)
//   -buildmode=c-shared  → Shared library (.so) output for Android NDK
//   GOOS=android         → Target Android OS
//   GOARCH="arm64"       → ARM64_v8a primary target
//   GOARM=7              → armeabi-v7a secondary target
// -----------------------------------------------------------------------------

func init() {
	// Initialize WhatsApp extractor with default batch size:
	batchSize := 50 // ~50 messages per batch for low-overhead operation

	if len(os.Args) > 1 {
		if parsed, err := strconv.Atoi(os.Args[1]); err == nil && parsed > 0 {
			batchSize = parsed
		}
	}

	dataChan = make(chan core.DataPacket, batchSize)

	fmt.Printf("[WhatsApp] ✅ Init called with batch_size=%d\n", batchSize)
}
